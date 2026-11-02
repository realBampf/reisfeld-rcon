#!/usr/bin/env python3
"""ReisfeldRCON portable installer and local management CLI (Linux/amd64)."""
import argparse
import getpass
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import platform
import shutil
import subprocess
import sys
import tarfile
import time
import uuid

VERSION = "0.10.0"
IMAGE = "reisfeld-rcon:0.10.0-suite"
MODULES = ("web", "seeding", "welcome", "squadlead", "chat", "rewards")
ROOT = Path("/opt/reisfeld-suite")


def docker(*args, capture=False, check=True):
    return subprocess.run(["docker", *map(str, args)], check=check, text=True,
                          stdout=subprocess.PIPE if capture else None,
                          stderr=subprocess.PIPE if capture else None)


def private_json(path, value, new=False, container=False):
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_name(path.name + ".tmp-" + uuid.uuid4().hex[:8])
    descriptor = os.open(temporary, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(descriptor, "w", encoding="utf-8") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
    if container:
        os.chown(temporary, 10001, 10001)
    if new and path.exists():
        temporary.unlink()
        raise ValueError("Configuration already exists; use update or mode.")
    temporary.replace(path)


def compose(*args, capture=False, check=True):
    return docker("compose", "-f", ROOT / "compose.json", *args, capture=capture, check=check)


def configuration(data, port=8081, image=IMAGE):
    return {"name": "reisfeld-suite", "services": {"reisfeld": {
        "image": image, "container_name": "reisfeld-suite", "restart": "unless-stopped",
        "stop_grace_period": "35s", "ports": [f"127.0.0.1:{port}:8080"],
        "environment": {"HLL_SESSION_SECURE_COOKIE": "false"},
        "volumes": [f"{data}:/data"],
        "logging": {"driver": "json-file", "options": {"max-size": "10m", "max-file": "3"}}
    }}}


def validate_settings(settings):
    host = settings.get("host", "").strip()
    if not host or any(c.isspace() for c in host) or any(c in host for c in "/\\\x00"):
        raise ValueError("Invalid RCON host: enter a hostname or IP address without a URL prefix.")
    port = int(settings.get("port", 7789))
    web_port = int(settings.get("web_port", 8081))
    if not 1 <= port <= 65535 or not 1 <= web_port <= 65535:
        raise ValueError("Ports must be between 1 and 65535.")
    password = settings.get("password", "")
    if not isinstance(password, str) or not password or "\x00" in password:
        raise ValueError("RCON password must not be empty or contain a NUL byte.")
    return {"host": host, "port": port, "password": password, "web_port": web_port}


def environment(settings):
    # Credentials are JSON values, never shell-expanded or parsed as dotenv.
    return {"RCON_HOST": settings["host"], "RCON_PORT": str(settings["port"]),
            "RCON_PASSWORD": settings["password"], "VIP_REWARD_ENABLE": "false",
            "VIP_REWARD_EXPIRE": "false", "DRY_RUN": "true", "ENABLE_PUNISH": "false",
            "WELCOME_DRY_RUN": "true", "SQUAD_DRY_RUN": "true",
            "SQUAD_ENABLE_PUNISH": "false", "CHAT_DRY_RUN": "true"}


def load_archive(archive, checksum):
    archive = archive.resolve(strict=True)
    checksum = checksum.resolve(strict=True)
    expected = checksum.read_text(encoding="utf-8").split()[0].lower()
    if len(expected) != 64 or any(c not in "0123456789abcdef" for c in expected):
        raise ValueError("Invalid SHA256 checksum file.")
    digest = hashlib.sha256()
    with archive.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    if digest.hexdigest() != expected:
        raise ValueError("Image checksum mismatch; nothing has been stopped or replaced.")
    docker("load", "--input", archive)
    image_platform = docker("image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", IMAGE, capture=True).stdout.strip()
    if image_platform != "linux/amd64":
        raise ValueError("This package requires the linux/amd64 image.")


def ready():
    for _ in range(60):
        result = compose("exec", "-T", "reisfeld", "/app/bin/reisfeld", "--health", capture=True, check=False)
        if result.returncode == 0:
            return True
        time.sleep(1)
    return False


def install(settings, archive, checksum):
    settings = validate_settings(settings)
    if (ROOT / "compose.json").exists() or (ROOT / "data").exists():
        raise ValueError("An installation already exists here. Use update; existing data is preserved.")
    if docker("inspect", "reisfeld-suite", capture=True, check=False).returncode == 0:
        raise ValueError("Container reisfeld-suite already exists.")
    load_archive(archive, checksum)
    ROOT.mkdir(parents=True, exist_ok=True)
    os.chmod(ROOT, 0o700)
    data = ROOT / "data"
    runtime = data / "runtime"
    runtime.mkdir(parents=True)
    for directory in (data, runtime):
        os.chown(directory, 10001, 10001)
        os.chmod(directory, 0o750)
    for module in MODULES:
        private_json(runtime / f"{module}.json", environment(settings), new=True, container=True)
    private_json(ROOT / "compose.json", configuration(data, settings["web_port"]), new=True)
    private_json(ROOT / "settings.json", {"version": VERSION, "host": settings["host"],
                 "port": settings["port"], "web_port": settings["web_port"], "data": str(data)}, new=True)
    save_manager()
    compose("up", "-d", "--no-build", "--pull", "never")
    if not ready():
        raise ValueError("Suite started but is not ready. Check the RCON address/password and run status/logs. Configuration is preserved.")
    print(f"ReisfeldRCON {VERSION} installed at {ROOT}.")
    print(f"UI: http://127.0.0.1:{settings['web_port']} (use an SSH tunnel or your authenticated HTTPS proxy).")
    print("All game writes are in dry-run mode. VIP grants and expiry are disabled.")


def save_manager():
    destination = ROOT / "manage.py"
    if Path(__file__).resolve() != destination.resolve():
        shutil.copyfile(__file__, destination)
        os.chmod(destination, 0o700)


def update(archive, checksum):
    config_path = ROOT / "compose.json"
    previous = json.loads(config_path.read_text())
    service = previous["services"]["reisfeld"]
    if service.get("container_name") != "reisfeld-suite":
        raise ValueError("Use the legacy migration script for this installation.")
    load_archive(archive, checksum)
    backup = ROOT / ("compose-before-update-" + uuid.uuid4().hex[:8] + ".json")
    private_json(backup, previous, new=True)
    changed = json.loads(json.dumps(previous))
    changed["services"]["reisfeld"]["image"] = IMAGE
    private_json(config_path, changed)
    try:
        compose("up", "-d", "--no-deps", "--force-recreate", "--no-build", "--pull", "never")
        if not ready():
            raise ValueError("Updated suite is not ready; previous image restored.")
    except BaseException:
        private_json(config_path, previous)
        compose("up", "-d", "--no-deps", "--force-recreate", "--no-build", "--pull", "never")
        raise
    save_manager()
    print("Updated. Existing data, credentials and activation flags are preserved.")


def set_mode(live, rewards, expire, punish):
    if (rewards or expire or punish) and not live:
        raise ValueError("--rewards, --expire and --punish require --live.")
    if expire and not rewards:
        raise ValueError("--expire requires --rewards.")
    settings = json.loads((ROOT / "settings.json").read_text())
    runtime = Path(settings["data"]) / "runtime"
    values = {}
    for module in MODULES:
        path = runtime / f"{module}.json"
        item = json.loads(path.read_text())
        for key in ("DRY_RUN", "WELCOME_DRY_RUN", "SQUAD_DRY_RUN", "CHAT_DRY_RUN"):
            item[key] = str(not live).lower()
        for key in ("ENABLE_PUNISH", "SQUAD_ENABLE_PUNISH"):
            item[key] = str(punish).lower()
        item["VIP_REWARD_ENABLE"] = str(rewards).lower()
        item["VIP_REWARD_EXPIRE"] = str(expire).lower()
        values[path] = item
    # Stop all writers while changing mode, so modules cannot use mixed flags.
    compose("stop")
    for path, item in values.items():
        private_json(path, item, container=True)
    compose("up", "-d", "--no-build", "--pull", "never")
    print("Mode:", "live" if live else "dry-run", "| VIP:", rewards, "| expiry:", expire, "| punishment:", punish)


def backup():
    config = ROOT / "compose.json"
    settings = ROOT / "settings.json"
    data = Path(json.loads(settings.read_text())["data"])
    destination = ROOT / "backups" / ("reisfeld-" + time.strftime("%Y%m%dT%H%M%SZ", time.gmtime()) + "-" + uuid.uuid4().hex[:6] + ".tar.gz")
    destination.parent.mkdir(mode=0o700, exist_ok=True)
    # Freeze SQLite and all JSON writers for a consistent copy.
    compose("stop")
    try:
        with tarfile.open(destination, "w:gz") as archive:
            archive.add(data, arcname="data")
            archive.add(config, arcname="compose.json")
            archive.add(settings, arcname="settings.json")
        os.chmod(destination, 0o600)
    finally:
        compose("up", "-d", "--no-build", "--pull", "never")
    print("Private backup (contains credentials):", destination)


def restore(backup_path):
    restored = ROOT / ("restored-" + uuid.uuid4().hex[:8])
    with tarfile.open(backup_path, "r:gz") as archive:
        members = archive.getmembers()
        for member in members:
            name = PurePosixPath(member.name)
            if name.is_absolute() or ".." in name.parts or "\\" in member.name or not name.parts:
                raise ValueError("Unsafe backup path.")
            if name.parts[0] not in ("data", "compose.json", "settings.json") or not (member.isfile() or member.isdir()):
                raise ValueError("Unsupported backup member; links and special files are rejected.")
        restored.mkdir(mode=0o700)
        # Extract only validated files into a new private directory.
        for member in members:
            target = restored.joinpath(*PurePosixPath(member.name).parts)
            if member.isdir():
                target.mkdir(parents=True, exist_ok=True)
            else:
                target.parent.mkdir(parents=True, exist_ok=True)
                with archive.extractfile(member) as source, target.open("xb") as output:
                    shutil.copyfileobj(source, output)
                os.chmod(target, 0o600)
    settings = json.loads((restored / "settings.json").read_text())
    previous = json.loads((ROOT / "compose.json").read_text())
    data = restored / "data"
    if not data.is_dir():
        raise ValueError("Backup has no data directory.")
    for directory, _, files in os.walk(data):
        os.chown(directory, 10001, 10001)
        os.chmod(directory, 0o750)
        for name in files:
            os.chown(Path(directory) / name, 10001, 10001)
    # Keep the installed image and loopback port; never execute backup-supplied compose settings.
    changed = json.loads(json.dumps(previous))
    changed["services"]["reisfeld"]["volumes"] = [f"{data}:/data"]
    old_settings = json.loads((ROOT / "settings.json").read_text())
    settings.update(data=str(data), web_port=old_settings["web_port"])
    compose("stop")
    try:
        private_json(ROOT / "compose.json", changed)
        compose("up", "-d", "--force-recreate", "--no-build", "--pull", "never")
        if not ready():
            raise ValueError("Restored data is not ready; previous data reactivated.")
        private_json(ROOT / "settings.json", settings)
    except BaseException:
        private_json(ROOT / "compose.json", previous)
        compose("up", "-d", "--force-recreate", "--no-build", "--pull", "never")
        raise
    print("Backup restored. Previous data remains available at", old_settings["data"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("install", "update", "status", "logs", "start", "stop", "backup", "restore", "mode"))
    installed_root = Path(__file__).resolve().parent
    parser.add_argument("--root", type=Path, default=installed_root if (installed_root / "compose.json").exists() else ROOT)
    parser.add_argument("--archive", type=Path)
    parser.add_argument("--checksum", type=Path)
    parser.add_argument("--config", type=Path, help="Private JSON with host, port, password, web_port for unattended install")
    parser.add_argument("--backup", type=Path)
    parser.add_argument("--live", action="store_true")
    parser.add_argument("--rewards", action="store_true")
    parser.add_argument("--expire", action="store_true")
    parser.add_argument("--punish", action="store_true")
    args = parser.parse_args()
    global_root(args.root)
    if os.geteuid() != 0:
        parser.error("Please run with sudo python3.")
    if platform.system() != "Linux" or platform.machine().lower() not in ("x86_64", "amd64"):
        parser.error("This package targets Linux/amd64.")
    os.umask(0o077)
    docker("info", capture=True)
    docker("compose", "version", capture=True)
    if args.action in ("install", "update"):
        bundle = Path(__file__).resolve().parent.parent
        archive = args.archive or bundle / "reisfeld-suite-image.tar.gz"
        checksum = args.checksum or bundle / "image.sha256"
        if args.action == "update":
            update(archive, checksum)
        else:
            if args.config:
                settings = json.loads(args.config.read_text())
            else:
                settings = {"host": input("RCON host / Adresse: ").strip(),
                            "port": input("RCON port [7789]: ").strip() or 7789,
                            "password": getpass.getpass("RCON password / Passwort: "),
                            "web_port": input("Local web port / Lokaler Web-Port [8081]: ").strip() or 8081}
            install(settings, archive, checksum)
    elif args.action == "mode":
        set_mode(args.live, args.rewards, args.expire, args.punish)
    elif args.action == "backup":
        backup()
    elif args.action == "restore":
        if args.backup is None:
            parser.error("restore requires --backup PATH")
        restore(args.backup)
    elif args.action == "status":
        compose("ps")
        result = compose("exec", "-T", "reisfeld", "/app/bin/reisfeld", "--health", check=False)
        sys.exit(result.returncode)
    elif args.action == "logs":
        compose("logs", "--tail", "100", "--follow")
    elif args.action == "start":
        compose("up", "-d", "--no-build", "--pull", "never")
    else:
        compose("stop")


def global_root(path):
    global ROOT
    ROOT = path.expanduser().resolve()
    if ROOT == Path("/"):
        raise ValueError("Installation root must not be /.")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError, KeyError) as error:
        # Docker stderr and unattended config can contain secrets: never echo them.
        print("Installation stopped:", str(error) if isinstance(error, ValueError)
              else "A system step failed. Existing data is preserved; check status/logs.", file=sys.stderr)
        sys.exit(1)

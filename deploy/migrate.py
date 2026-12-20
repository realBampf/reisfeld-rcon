#!/usr/bin/env python3
"""Preserve the five known containers and prepare a separate suite deployment.

Secrets stay in root-only files on the VPS. No Docker socket is exposed to the app.
The old containers and their original data are never deleted or rewritten.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import subprocess
import sys
import time
import uuid

IMAGE = "reisfeld-rcon:0.11.3-suite"
ROOT = Path(os.environ.get("REISFELD_MIGRATION_ROOT", os.path.expanduser("~" + os.environ.get("SUDO_USER", "")) + "/reisfeld-suite"))
CONTAINERS = {"web": "bampf-web", "seeding": "bampf-monitor", "chat": "bampf-chat",
              "squadlead": "bampf-squad", "welcome": "bampf-welcome"}
COMMON = {"VIP_REWARD_ENGINE": "sqlite", "VIP_REWARD_DB": "/data/rewards/rewards.sqlite",
          "MONITOR_STATUS_DIR": "/data/status/modules", "SEEDING_STATUS_PATH": "/data/status/seeding.json",
          "REISFELD_MODULE_CONFIG_DIR": "/data/runtime", "REISFELD_DATA_DIR": "/data"}


def docker(*args, capture=False, check=True):
    return subprocess.run(["docker", *args], check=check, text=True,
                          stdout=subprocess.PIPE if capture else None,
                          stderr=subprocess.PIPE if capture else None)


def write_private(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, "w") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def environment(container):
    return dict(entry.split("=", 1) for entry in container["Config"].get("Env", []) if "=" in entry)


def remap(value, mounts):
    for mount in sorted(mounts, key=lambda item: len(item["Destination"]), reverse=True):
        target = mount["Destination"].rstrip("/")
        if value == target or value.startswith(target + "/"):
            suffix = value[len(target):]
            return "/data/imported/" + source_key(mount["Source"]) + suffix
    return value


def source_key(source):
    return hashlib.sha256(source.encode()).hexdigest()[:16]


def build_plan(containers):
    envs = {name: environment(container) for name, container in containers.items()}
    reference = tuple(envs["seeding"].get(key, "") for key in ("RCON_HOST", "RCON_PORT", "RCON_PASSWORD"))
    if not all(reference):
        raise ValueError("RCON-Zugang des Seeding-Monitors fehlt")
    for name in ("chat", "welcome", "squadlead"):
        target = tuple(envs[name].get(key, "") for key in ("RCON_HOST", "RCON_PORT", "RCON_PASSWORD"))
        if target != reference:
            raise ValueError(f"{name}: abweichender RCON-Zugang; Zusammenlegung abgebrochen")
    if containers["web"]["HostConfig"].get("NetworkMode") == "host":
        raise ValueError("Webcontainer verwendet Host-Netzwerk; manuelle Migration erforderlich")
    bindings = containers["web"]["HostConfig"].get("PortBindings", {}).get("8080/tcp", [])
    if not any(binding.get("HostIp") == "127.0.0.1" and binding.get("HostPort") == "8081" for binding in bindings):
        raise ValueError("Erwartete Webbindung 127.0.0.1:8081 fehlt")
    sources = {}
    rewritten = {}
    for name, container in containers.items():
        mounts = container.get("Mounts", [])
        for mount in mounts:
            source = mount["Source"]
            if source in ("/", "/etc", "/var", "/var/run", "/run") or source.endswith(".sock"):
                raise ValueError(f"Nicht unterstuetzter Mount bei {name}")
            sources[source] = source_key(source)
        rewritten[name] = {key: remap(value, mounts) for key, value in envs[name].items()}
        rewritten[name].update(COMMON)
        # Every module refers to the same validated game server.
        rewritten[name].update(dict(zip(("RCON_HOST", "RCON_PORT", "RCON_PASSWORD"), reference)))
    legacy_dir = envs["seeding"].get("VIP_REWARD_DIR", "")
    if not legacy_dir:
        raise ValueError("VIP_REWARD_DIR fehlt; vorhandene Reward-Daten muessen zuerst lokalisiert werden")
    mapped_legacy = remap(legacy_dir, containers["seeding"].get("Mounts", []))
    if not mapped_legacy.startswith("/data/imported/"):
        raise ValueError("VIP-Verzeichnis ist kein persistenter Mount; Migration abgebrochen")
    common = dict(COMMON)
    common.update(dict(zip(("RCON_HOST", "RCON_PORT", "RCON_PASSWORD"), reference)))
    common.update({"VIP_REWARD_DIR": mapped_legacy,
                   "VIP_PROTECTION_PATH": mapped_legacy + "/permanent-vips.json",
                   "VIP_REWARD_ENABLE": "false", "VIP_REWARD_EXPIRE": "false"})
    for values in rewritten.values():
        values.update({"VIP_REWARD_DIR": mapped_legacy,
                       "VIP_PROTECTION_PATH": common["VIP_PROTECTION_PATH"],
                       "VIP_REWARD_ENABLE": "false", "VIP_REWARD_EXPIRE": "false"})
    chat_path = envs["chat"].get("CHAT_CONFIG_PATH", "")
    if chat_path:
        rewritten["web"]["CHAT_CONFIG_PATH"] = remap(chat_path, containers["chat"].get("Mounts", []))
    else:
        # Preserve the chat module's built-in command behavior if it had no file.
        rewritten["chat"]["CHAT_CONFIG_PATH"] = ""
    for key, default in (("MONITOR_CONFIG_DIR", "/data/monitors"), ("CHAT_CONFIG_PATH", "/data/chat/chat-config.json")):
        if key not in rewritten["web"]:
            rewritten["web"][key] = remap(default, containers["web"].get("Mounts", []))
    rewritten["rewards"] = dict(common)
    return {"containers": {name: {"name": CONTAINERS[name], "id": value["Id"],
                                 "running": value["State"]["Running"]} for name, value in containers.items()},
            "sources": sources, "module_env": rewritten, "common_env": common,
            "previous_reward_enabled": envs["seeding"].get("VIP_REWARD_ENABLE") == "true"}


def current_containers():
    return {name: json.loads(docker("inspect", value, capture=True).stdout)[0]
            for name, value in CONTAINERS.items()}


def snapshot(plan, data):
    imported = data / "imported"
    imported.mkdir(parents=True, exist_ok=True)
    for source, key in plan["sources"].items():
        original = Path(source)
        destination = imported / key
        if original.is_symlink():
            raise ValueError("Mountquelle ist ein Symlink; manuelle Pruefung erforderlich")
        if original.is_dir():
            shutil.copytree(original, destination, symlinks=True)
        elif original.is_file():
            shutil.copy2(original, destination)
        else:
            raise ValueError(f"Mountquelle nicht lesbar: {source}")
    runtime = data / "runtime"
    runtime.mkdir(parents=True, exist_ok=True)
    for name, values in plan["module_env"].items():
        write_private(runtime / f"{name}.json", values)
    for relative in ("rewards", "status/modules", "chat", "monitors"):
        (data / relative).mkdir(parents=True, exist_ok=True)
    # Preserve configuration baked into the previous web image as well.
    config_copy = data / "imported" / "web-config.toml"
    result = docker("cp", "bampf-web:/app/config.toml", str(config_copy), capture=True, check=False)
    if result.returncode == 0:
        path = runtime / "web.json"
        values = json.loads(path.read_text())
        values["HLL_CONFIG_PATH"] = "/data/imported/web-config.toml"
        path.write_text(json.dumps(values, indent=2) + "\n")
    # Only the new copies are assigned to the suite user. Original files stay intact.
    for directory, subdirs, files in os.walk(data, followlinks=False):
        os.chown(directory, 10001, 10001)
        os.chmod(directory, 0o750)
        for filename in files:
            path = Path(directory) / filename
            if not path.is_symlink():
                os.chown(path, 10001, 10001)


def compose_config(plan, data):
    return {"name": "reisfeld-suite", "services": {"reisfeld": {
        "image": IMAGE, "container_name": "bampf-suite", "restart": "unless-stopped",
        "stop_grace_period": "35s", "ports": ["127.0.0.1:8081:8080"],
        "environment": plan["common_env"], "volumes": [f"{data}:/data"],
        "logging": {"driver": "json-file", "options": {"max-size": "10m", "max-file": "3"}}
    }}}


def prepare():
    if (ROOT / "plan.json").exists():
        raise ValueError("Es existiert bereits ein vorbereiteter Umstieg. Plan zuerst pruefen.")
    containers = current_containers()
    plan = build_plan(containers)
    ROOT.mkdir(parents=True, exist_ok=True)
    os.chmod(ROOT, 0o700)
    write_private(ROOT / ("previous-containers-" + uuid.uuid4().hex[:8] + ".json"), containers)
    data = ROOT / ("preflight-" + uuid.uuid4().hex[:8])
    snapshot(plan, data)
    write_private(ROOT / "plan.json", plan)
    print("Vorbereitung abgeschlossen. Bestehende Container laufen unveraendert weiter.")
    print("Konfiguration und Datenkopien liegen geschuetzt unter", ROOT)
    print("VIP-Vergabe und automatische Entfernung bleiben beim ersten Start deaktiviert.")


def wait_ready():
    for _ in range(45):
        result = docker("exec", "bampf-suite", "/app/bin/reisfeld", "--health", capture=True, check=False)
        if result.returncode == 0:
            return True
        time.sleep(1)
    return False


def restore_previous(plan):
    docker("stop", "bampf-suite", check=False)
    for value in plan["containers"].values():
        existing = json.loads(docker("inspect", value["name"], capture=True).stdout)[0]
        if existing["Id"] != value["id"]:
            raise ValueError("Alter Container wurde zwischenzeitlich ersetzt; Rueckweg angehalten")
        if value["running"]:
            docker("start", value["name"])


def install(archive):
    plan = json.loads((ROOT / "plan.json").read_text())
    current = current_containers()
    for name, value in current.items():
        if value["Id"] != plan["containers"][name]["id"]:
            raise ValueError("Container seit Vorbereitung geaendert; Umstieg abgebrochen")
    if docker("inspect", "bampf-suite", capture=True, check=False).returncode == 0:
        raise ValueError("bampf-suite existiert bereits; kein automatisches Ueberschreiben")
    docker("load", "--input", str(archive.resolve()))
    platform = docker("image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", IMAGE, capture=True).stdout.strip()
    if platform != "linux/amd64":
        raise ValueError("Unerwartete Image-Plattform")
    switched = False
    try:
        # Freeze all old writers before taking the final data copy.
        for value in plan["containers"].values():
            if value["running"]:
                switched = True
                docker("stop", "--time", "20", value["name"])
        data = ROOT / ("data-" + uuid.uuid4().hex[:8])
        snapshot(plan, data)
        config = ROOT / "compose.json"
        write_private(config, compose_config(plan, data))
        command = ["compose", "-f", str(config)]
        # This command performs local migration only and opens no RCON connection.
        docker(*command, "run", "--rm", "--no-deps", "--entrypoint", "/app/bin/rewardsctl", "reisfeld")
        docker(*command, "up", "-d", "--no-build", "--pull", "never", "reisfeld")
        if not wait_ready():
            raise ValueError("Suite meldet nicht alle Module bereit")
        write_private(ROOT / "installed.json", {"data": str(data), "installed_at": time.time()})
        print("Suite aktiv auf 127.0.0.1:8081. Alte Container und Originaldaten sind erhalten.")
        print("Bitte Chatbefehle und Live View pruefen. VIP-Vergabe bleibt bis zur Freigabe deaktiviert.")
    except BaseException:
        if switched:
            print("Umstieg fehlgeschlagen; bisherige Container werden wieder gestartet.", file=sys.stderr)
            restore_previous(plan)
        raise


def activate_rewards(expire):
    installed = json.loads((ROOT / "installed.json").read_text())
    data = Path(installed["data"])
    # Re-run read-only-to-game validation before allowing live grants.
    docker("compose", "-f", str(ROOT / "compose.json"), "run", "--rm", "--no-deps",
           "--entrypoint", "/app/bin/rewardsctl", "reisfeld")
    for name in ("web", "rewards"):
        path = data / "runtime" / f"{name}.json"
        values = json.loads(path.read_text())
        values["VIP_REWARD_ENABLE"] = "true"
        values["VIP_REWARD_EXPIRE"] = "true" if expire else "false"
        path.write_text(json.dumps(values, indent=2) + "\n")
    docker("restart", "bampf-suite")
    print("VIP-Vergabe freigegeben. Automatische Entfernung:", "aktiv" if expire else "deaktiviert")
    print("Unklare historische Auftraege bleiben einzeln zur Pruefung markiert.")


def update(archive):
    config_path = ROOT / "compose.json"
    previous = json.loads(config_path.read_text())
    if previous["services"]["reisfeld"]["container_name"] != "bampf-suite":
        raise ValueError("Unerwarteter Suite-Container")
    docker("load", "--input", str(archive.resolve()))
    backup = ROOT / ("compose-before-update-" + uuid.uuid4().hex[:8] + ".json")
    write_private(backup, previous)
    changed = json.loads(json.dumps(previous))
    changed["services"]["reisfeld"]["image"] = IMAGE
    temporary = ROOT / ("compose-update-" + uuid.uuid4().hex[:8] + ".json")
    write_private(temporary, changed)
    temporary.replace(config_path)
    command = ["compose", "-f", str(config_path)]
    try:
        docker(*command, "up", "-d", "--no-deps", "--force-recreate", "--no-build", "--pull", "never", "reisfeld")
        if not wait_ready():
            raise ValueError("Aktualisierte Suite meldet nicht alle Module bereit")
    except BaseException:
        config_path.write_text(json.dumps(previous, indent=2) + "\n")
        docker(*command, "up", "-d", "--no-deps", "--force-recreate", "--no-build", "--pull", "never", "reisfeld")
        raise
    print("Suite aktualisiert. Bestehende Daten und Freigaben sind erhalten.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "install", "rollback", "activate-rewards", "update"))
    parser.add_argument("--archive", type=Path)
    parser.add_argument("--expire", action="store_true")
    args = parser.parse_args()
    if os.geteuid() != 0:
        parser.error("Bitte mit sudo python3 ausfuehren")
    os.umask(0o077)
    if args.action == "prepare":
        prepare()
    elif args.action in ("install", "update"):
        if args.archive is None or not args.archive.is_file():
            parser.error("--archive mit vorhandenem Image-TAR erforderlich")
        if args.action == "update":
            update(args.archive)
        else:
            install(args.archive)
    elif args.action == "activate-rewards":
        activate_rewards(args.expire)
    else:
        restore_previous(json.loads((ROOT / "plan.json").read_text()))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        # Docker stderr can contain environment values; do not echo it here.
        print("Migration angehalten:", str(error) if not isinstance(error, subprocess.CalledProcessError)
              else "Ein Docker-Schritt ist fehlgeschlagen; bestehende Daten bleiben erhalten.", file=sys.stderr)
        sys.exit(1)

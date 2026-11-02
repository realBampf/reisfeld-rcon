import hashlib
import importlib.util
import io
import json
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch
from types import SimpleNamespace

spec = importlib.util.spec_from_file_location("installer", Path(__file__).with_name("install.py"))
installer = importlib.util.module_from_spec(spec)
spec.loader.exec_module(installer)


class InstallerTests(unittest.TestCase):
    def test_credentials_are_json_values_and_installation_is_private_and_dry_run(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory) / "suite"
            secret = ' $HOME ${oops} `id` "quote" \\ €\nsecond line'
            settings = {"host": "game.example.test", "password": secret, "port": 7789, "web_port": 18088}
            with patch.object(installer, "ROOT", root), patch.object(installer, "load_archive"), \
                 patch.object(installer, "docker", return_value=SimpleNamespace(returncode=1)), \
                 patch.object(installer, "compose"), patch.object(installer, "ready", return_value=True):
                installer.install(settings, Path("image"), Path("hash"))
                for name in installer.MODULES:
                    path = root / "data/runtime" / (name + ".json")
                    values = json.loads(path.read_text())
                    self.assertEqual(values["RCON_PASSWORD"], secret)
                    self.assertEqual(values["VIP_REWARD_ENABLE"], "false")
                    self.assertEqual(values["VIP_REWARD_EXPIRE"], "false")
                    self.assertEqual(values["CHAT_DRY_RUN"], "true")
                    self.assertEqual(path.stat().st_mode & 0o777, 0o600)
                    self.assertEqual(path.stat().st_uid, 10001)
                config = json.loads((root / "compose.json").read_text())
                self.assertEqual(config["services"]["reisfeld"]["ports"], ["127.0.0.1:18088:8080"])
                self.assertNotIn(secret, (root / "compose.json").read_text())
                self.assertEqual(root.stat().st_mode & 0o777, 0o700)
                with self.assertRaises(ValueError):
                    installer.install(settings, Path("image"), Path("hash"))

    def test_bad_checksum_prevents_docker_load(self):
        with tempfile.TemporaryDirectory() as directory:
            archive = Path(directory) / "image.tar.gz"
            archive.write_bytes(b"changed image")
            checksum = Path(directory) / "image.sha256"
            checksum.write_text(hashlib.sha256(b"original image").hexdigest())
            with patch.object(installer, "docker") as docker:
                with self.assertRaises(ValueError):
                    installer.load_archive(archive, checksum)
                docker.assert_not_called()

    def test_update_failure_restores_previous_image_and_preserves_runtime(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            config = installer.configuration(root / "data", image="previous")
            installer.private_json(root / "compose.json", config)
            runtime = root / "data/runtime/web.json"
            installer.private_json(runtime, {"VIP_REWARD_ENABLE": "true", "RCON_PASSWORD": "secret"})
            original_bytes = runtime.read_bytes()
            with patch.object(installer, "ROOT", root), patch.object(installer, "load_archive"), \
                 patch.object(installer, "compose") as compose, patch.object(installer, "ready", return_value=False):
                with self.assertRaises(ValueError):
                    installer.update(Path("archive"), Path("hash"))
            self.assertEqual(json.loads((root / "compose.json").read_text()), config)
            self.assertEqual(runtime.read_bytes(), original_bytes)
            self.assertEqual(compose.call_count, 2)

    def test_mode_explicit_flags_and_secret_preservation(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            installer.private_json(root / "settings.json", {"data": str(root / "data")})
            for module in installer.MODULES:
                installer.private_json(root / "data/runtime" / (module + ".json"), {"RCON_PASSWORD": "kept"})
            with patch.object(installer, "ROOT", root), patch.object(installer, "compose"):
                with self.assertRaises(ValueError):
                    installer.set_mode(False, True, False, False)
                with self.assertRaises(ValueError):
                    installer.set_mode(True, False, True, False)
                installer.set_mode(True, True, True, False)
            value = json.loads((root / "data/runtime/rewards.json").read_text())
            self.assertEqual(value["RCON_PASSWORD"], "kept")
            self.assertEqual(value["VIP_REWARD_EXPIRE"], "true")
            self.assertEqual(value["ENABLE_PUNISH"], "false")

    def test_backup_stops_writers_and_restarts_even_when_copy_fails(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            installer.private_json(root / "settings.json", {"data": str(root / "data")})
            installer.private_json(root / "compose.json", installer.configuration(root / "data"))
            with patch.object(installer, "ROOT", root), patch.object(installer, "compose") as compose:
                with self.assertRaises(FileNotFoundError):
                    installer.backup()
                self.assertEqual(compose.call_args_list[0].args, ("stop",))
                self.assertEqual(compose.call_args_list[-1].args[0], "up")

    def test_restore_rejects_traversal_and_links_before_stopping(self):
        with tempfile.TemporaryDirectory() as directory:
            for name, kind in (("../escape", tarfile.REGTYPE), ("data/link", tarfile.SYMTYPE)):
                path = Path(directory) / "bad.tar.gz"
                with tarfile.open(path, "w:gz") as archive:
                    member = tarfile.TarInfo(name)
                    member.type = kind
                    member.linkname = "/etc/shadow"
                    archive.addfile(member, io.BytesIO())
                with patch.object(installer, "ROOT", Path(directory)), patch.object(installer, "compose") as compose:
                    with self.assertRaises(ValueError):
                        installer.restore(path)
                    compose.assert_not_called()

    def test_restore_uses_current_safe_compose_and_keeps_old_data(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            data = root / "data"
            installer.private_json(data / "runtime/web.json", {"RCON_PASSWORD": "backup-secret"})
            installer.private_json(root / "settings.json", {"data": str(data), "web_port": 8081})
            installer.private_json(root / "compose.json", installer.configuration(data))
            with patch.object(installer, "ROOT", root), patch.object(installer, "compose"), patch.object(installer, "ready", return_value=True):
                installer.backup()
                backup = next((root / "backups").glob("*.tar.gz"))
                self.assertEqual(backup.stat().st_mode & 0o777, 0o600)
                installer.private_json(data / "runtime/web.json", {"RCON_PASSWORD": "changed"})
                installer.restore(backup)
            restored = Path(json.loads((root / "settings.json").read_text())["data"])
            self.assertEqual(json.loads((restored / "runtime/web.json").read_text())["RCON_PASSWORD"], "backup-secret")
            self.assertEqual(json.loads((data / "runtime/web.json").read_text())["RCON_PASSWORD"], "changed")
            config = json.loads((root / "compose.json").read_text())
            self.assertEqual(config["services"]["reisfeld"]["ports"], ["127.0.0.1:8081:8080"])


if __name__ == "__main__":
    unittest.main()

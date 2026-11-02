import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
from types import SimpleNamespace

spec = importlib.util.spec_from_file_location("migrate", Path(__file__).with_name("migrate.py"))
migrate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(migrate)


def fixture():
    result = {}
    for module, name in migrate.CONTAINERS.items():
        env = [] if module == "web" else ["RCON_HOST=game", "RCON_PORT=7789", "RCON_PASSWORD=private-value"]
        if module == "seeding":
            env += ["VIP_REWARD_DIR=/old-rewards", "SEEDING_CONFIG_PATH=/old-config/seeding.json", "DRY_RUN=false", "VIP_REWARD_ENABLE=true"]
        if module == "chat":
            env += ["CHAT_CONFIG_PATH=/old-chat/chat-config.json", "CHAT_DRY_RUN=false"]
        mounts = [{"Source": "/home/operator/legacy-rcon/rewards", "Destination": "/old-rewards"},
                  {"Source": "/home/operator/legacy-rcon/config", "Destination": "/old-config"}]
        if module == "chat":
            mounts += [{"Source": "/home/operator/legacy-rcon/chat-data", "Destination": "/old-chat"}]
        result[module] = {"Id": name + "-id", "Config": {"Env": env}, "State": {"Running": True},
                          "HostConfig": {"PortBindings": {"8080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "8081"}]}},
                          "Mounts": mounts}
    return result


class MigrationTests(unittest.TestCase):
    def test_preserves_live_modes_and_maps_paths_consistently(self):
        original = fixture()
        saved = copy.deepcopy(original)
        plan = migrate.build_plan(original)
        self.assertEqual(original, saved)
        self.assertEqual(plan["module_env"]["seeding"]["DRY_RUN"], "false")
        self.assertEqual(plan["module_env"]["chat"]["CHAT_DRY_RUN"], "false")
        self.assertEqual(plan["module_env"]["web"]["CHAT_CONFIG_PATH"], plan["module_env"]["chat"]["CHAT_CONFIG_PATH"])
        self.assertTrue(plan["common_env"]["VIP_REWARD_DIR"].startswith("/data/imported/"))
        for module in plan["module_env"].values():
            self.assertEqual(module["VIP_REWARD_ENABLE"], "false")
            self.assertEqual(module["RCON_PASSWORD"], "private-value")
        self.assertTrue(plan["previous_reward_enabled"])

    def test_different_target_rejected(self):
        original = fixture()
        original["chat"]["Config"]["Env"][0] = "RCON_HOST=other-game"
        with self.assertRaisesRegex(ValueError, "abweichender"):
            migrate.build_plan(original)

    def test_unpersisted_rewards_rejected(self):
        original = fixture()
        original["seeding"]["Config"]["Env"][3] = "VIP_REWARD_DIR=/not-mounted"
        with self.assertRaisesRegex(ValueError, "persistenter"):
            migrate.build_plan(original)

    def test_docker_socket_not_copied(self):
        original = fixture()
        original["web"]["Mounts"].append({"Source": "/var/run/docker.sock", "Destination": "/var/run/docker.sock"})
        with self.assertRaisesRegex(ValueError, "Mount"):
            migrate.build_plan(original)

    def test_nested_mount_uses_most_specific_mapping(self):
        mounts = [{"Source": "/data", "Destination": "/config"}, {"Source": "/chat", "Destination": "/config/chat"}]
        self.assertEqual(migrate.remap("/config/chat/settings.json", mounts),
                         "/data/imported/" + migrate.source_key("/chat") + "/settings.json")

    def test_private_output_is_not_world_readable(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "runtime.json"
            migrate.write_private(path, {"RCON_PASSWORD": "test-private"})
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)
            with self.assertRaises(FileExistsError):
                migrate.write_private(path, {"overwrite": True})

    def test_prepare_install_and_activation_keep_original_data(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory) / "suite"
            source = Path(directory) / "original"
            source.mkdir()
            (source / "permanent-vips.json").write_text('{"version":1,"type":"reisfeld-permanent-vip-protection","protected_player_ids":[]}')
            original = fixture()
            for container in original.values():
                for mount in container["Mounts"]:
                    mount["Source"] = str(source)
            calls = []
            def fake_docker(*args, **kwargs):
                calls.append(args)
                if args[:2] == ("inspect", "bampf-suite"):
                    return SimpleNamespace(returncode=1, stdout="")
                if args[:2] == ("image", "inspect"):
                    return SimpleNamespace(returncode=0, stdout="linux/amd64\n")
                if args[:1] == ("cp",):
                    return SimpleNamespace(returncode=1, stdout="")
                return SimpleNamespace(returncode=0, stdout="")
            archive = Path(directory) / "suite.tar"
            archive.write_text("fixture")
            with patch.object(migrate, "ROOT", root), patch.object(migrate, "current_containers", return_value=original), patch.object(migrate, "docker", side_effect=fake_docker), patch.object(migrate, "wait_ready", return_value=True):
                migrate.prepare()
                self.assertFalse(any(call[0] == "stop" for call in calls))
                migrate.install(archive)
                self.assertTrue((root / "installed.json").is_file())
                installed = json.loads((root / "installed.json").read_text())
                data = Path(installed["data"])
                self.assertEqual(json.loads((data / "runtime/rewards.json").read_text())["VIP_REWARD_ENABLE"], "false")
                migrate.activate_rewards(False)
                self.assertEqual(json.loads((data / "runtime/rewards.json").read_text())["VIP_REWARD_ENABLE"], "true")
                self.assertEqual(json.loads((data / "runtime/web.json").read_text())["VIP_REWARD_ENABLE"], "true")
                self.assertTrue((source / "permanent-vips.json").is_file())
                self.assertFalse(any(call[0] == "rm" for call in calls))

    def test_install_failure_restores_previous_containers(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            original = fixture()
            plan = migrate.build_plan(original)
            migrate.write_private(root / "plan.json", plan)
            archive = root / "image.tar"
            archive.write_text("fixture")
            calls = []
            def fake_docker(*args, **kwargs):
                calls.append(args)
                if args[:2] == ("inspect", "bampf-suite"):
                    return SimpleNamespace(returncode=1, stdout="")
                if args[:2] == ("image", "inspect"):
                    return SimpleNamespace(returncode=0, stdout="linux/amd64")
                if args[0] == "inspect":
                    container = next(value for name, value in original.items() if migrate.CONTAINERS[name] == args[1])
                    return SimpleNamespace(returncode=0, stdout=json.dumps([container]))
                return SimpleNamespace(returncode=0, stdout="")
            with patch.object(migrate, "ROOT", root), patch.object(migrate, "current_containers", return_value=original), patch.object(migrate, "docker", side_effect=fake_docker), patch.object(migrate, "snapshot", side_effect=ValueError("snapshot failed")):
                with self.assertRaisesRegex(ValueError, "snapshot failed"):
                    migrate.install(archive)
            starts = {call[1] for call in calls if call[0] == "start"}
            self.assertEqual(starts, set(migrate.CONTAINERS.values()))
            self.assertFalse(any(call[0] == "rm" for call in calls))

    def test_update_preserves_runtime_flags_and_recovers_old_image(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            original = {"services": {"reisfeld": {"container_name": "bampf-suite", "image": "previous-image", "environment": {"VIP_REWARD_ENABLE": "false"}, "volumes": ["/persistent:/data"]}}}
            config = root / "compose.json"
            migrate.write_private(config, original)
            archive = root / "image.tar"
            archive.write_text("fixture")
            calls = []
            with patch.object(migrate, "ROOT", root), patch.object(migrate, "docker", side_effect=lambda *args, **kwargs: calls.append(args)), patch.object(migrate, "wait_ready", return_value=True):
                migrate.update(archive)
            updated = json.loads(config.read_text())
            self.assertEqual(updated["services"]["reisfeld"]["image"], migrate.IMAGE)
            self.assertEqual(updated["services"]["reisfeld"]["environment"], original["services"]["reisfeld"]["environment"])
            self.assertEqual(updated["services"]["reisfeld"]["volumes"], original["services"]["reisfeld"]["volumes"])
            config.write_text(json.dumps(original))
            with patch.object(migrate, "ROOT", root), patch.object(migrate, "docker", side_effect=lambda *args, **kwargs: None), patch.object(migrate, "wait_ready", return_value=False):
                with self.assertRaisesRegex(ValueError, "bereit"):
                    migrate.update(archive)
            self.assertEqual(json.loads(config.read_text()), original)


if __name__ == "__main__":
    unittest.main()

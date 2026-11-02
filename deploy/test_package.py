import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("package", Path(__file__).with_name("package.py"))
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class PackageTests(unittest.TestCase):
    def test_operator_data_and_legacy_documents_are_not_exported(self):
        for path in (".env", ".git/config", "config/chat-config.json", "seeding-config.live.json",
                     "deploy/data/rewards.sqlite", "deploy/runtime/web.json", "deploy/settings.json",
                     "deploy/compose.json", "frontend/assets/docs/ReisfeldRCON_Spec_und_Dokumentation.pdf",
                     "SUITE-README.md", "frontend/node_modules/module.js"):
            self.assertFalse(package.public_file(Path(path)), path)

    def test_source_defaults_and_installation_files_are_exported(self):
        for path in (".gitignore", "Dockerfile", "go.mod", "LICENSE", "THIRD_PARTY_NOTICES.md", "install.sh", "deploy/install.py",
                     "deploy/defaults/chat/chat-config.json", "frontend/js/core/i18n.js",
                     "frontend/tests/i18n.test.mjs", ".github/workflows/ci.yml", "docs/INSTALL.en.md",
                     "frontend/assets/docs/installation.html"):
            self.assertTrue(package.public_file(Path(path)), path)


if __name__ == "__main__":
    unittest.main()

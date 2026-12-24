import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch, call
from tools import reader as r


class ReaderTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.out = Path(tmp.name)
        self.state = {"identity": "reader", "uid": 10123, "boot": "live",
                      "target": "a" * 64, "hashes": {"TolinoTunnel.apk": "signed", r.MAINT: "b" * 64}}
        self.stock = r.SPEC["boot"]["sha256"]

    def fake(self, name, value=None, **kw):
        patcher = patch.object(r, name, return_value=value, **kw)
        self.addCleanup(patcher.stop)
        return patcher.start()

    def test_device_count_and_mode(self):
        run = self.fake("command")
        for rows in ("", "one\toffline", "one\tdevice\ntwo\tdevice", "one\trecovery"):
            run.return_value = "List of devices attached\n" + rows
            with self.assertRaises(RuntimeError):
                r.devices("device")

    def test_preflight(self):
        self.fake("devices", "reader")
        values = {"getprop ro.hardware": "E80K00",
                  "getprop ro.build.display.id": "KOT49H.120779.b5779db",
                  "getprop ro.product.cpu.abi": "armeabi-v7a",
                  "getprop ro.build.version.sdk": "19",
                  "getprop sys.boot_completed": "1", "dumpsys battery": "level: 90",
                  "dumpsys window windows | grep mCurrentFocus": "Launcher",
                  "ls /dev/tun": "/dev/tun"}
        self.fake("shell", side_effect=values.get)
        self.assertEqual(r.check_android(), "reader")
        for key in values:
            with patch.dict(values, {key: "level: 22" if key == "dumpsys battery" else
                                     "UsbStorageActivity" if "window" in key else "unknown"}):
                with self.assertRaises(RuntimeError):
                    r.check_android()

    def test_uid(self):
        shell = self.fake("shell", "userId=10123 gids=[1, 2]")
        self.assertEqual(r.app_uid(), 10123)
        for reply in ("", "userId=0", "userId=20000", "userId=10123 userId=10124"):
            shell.return_value = reply
            with self.assertRaises(RuntimeError):
                r.app_uid()

    def test_invalid_fixtures(self):
        (self.out / r.BACKUPS[0]).write_bytes(b"short")
        with self.assertRaises(RuntimeError):
            r.verify_backup(self.out)
        (self.out / r.ANDROID).write_bytes(b"a" * 4100000)
        (self.out / "target.sha256").write_text("0" * 64)
        with self.assertRaises(RuntimeError):
            r.target(self.out)

    def simulate(self, restore=False):
        self.fake("load_state", self.state)
        self.fake("app_uid", 10123)
        self.fake("verify_controller")
        self.fake("devices", "reader")
        self.fake("verify_service")
        self.fake("disconnected")
        self.fake("check_android")
        self.fake("boot_id", "live")
        self.fake("confirm")
        self.fake("ram_boot")
        self.fake("wait_for")
        self.fake("adb")
        self.fake("shell", "")
        current, wanted = self.stock, self.state["target"]
        if restore:
            current, wanted = wanted, current
        ready = ["READY " + current]
        self.fake("log_until", side_effect=[ready, ready, ready + [
            "WRITING " + wanted, "VERIFIED " + wanted, "exit 0"]])

    def test_install(self):
        self.simulate()
        r.change(self.out, "reader", False)
        r.shell.assert_called_once_with("echo install-verified > /dev/tolino/request")
        r.adb.assert_called_once_with("reboot")
        self.assertEqual([x.args[1] for x in r.confirm.call_args_list], ["TESTED", "INSTALL"])

    def test_restore(self):
        self.simulate(True)
        r.change(self.out, "reader", True)
        self.assertEqual(r.shell.call_args_list[0], call("echo restore-stock > /dev/tolino/request"))
        r.adb.assert_called_once_with("reboot")

    def test_wrong_device_or_reboot(self):
        self.simulate()
        with self.assertRaises(RuntimeError):
            r.change(self.out, "other", False)
        r.boot_id.return_value = "different"
        with self.assertRaises(RuntimeError):
            r.change(self.out, "reader", False)
        r.ram_boot.assert_not_called()
        r.shell.assert_not_called()

    def test_unknown_partition(self):
        self.simulate()
        r.log_until.side_effect = [["READY unknown"]]
        with self.assertRaises(RuntimeError):
            r.change(self.out, "reader", False)
        r.shell.assert_not_called()

    def test_user_cancels(self):
        self.simulate()
        r.confirm.side_effect = [None, RuntimeError("cancelled")]
        with self.assertRaises(RuntimeError):
            r.change(self.out, "reader", False)
        r.shell.assert_not_called()

    def test_bad_readback(self):
        self.simulate()
        ready = ["READY " + self.stock]
        r.log_until.side_effect = [ready, ready, ready + ["VERIFIED wrong", "exit 0"]]
        with self.assertRaises(RuntimeError):
            r.change(self.out, "reader", False)
        r.adb.assert_not_called()

    def test_temporary_boot_sequence(self):
        firmware = self.out / "firmware.zip"
        firmware.write_bytes(b"fixture")
        folder = self.out / "new"
        self.fake("shell", "")
        self.fake("adb", "Success")
        self.fake("build")
        self.fake("verify_controller")
        self.fake("check_android")
        self.fake("after_boot")
        self.fake("wait_for")
        self.fake("verify_service")
        self.fake("verify_backup")
        self.fake("app_uid", 10123)
        self.fake("boot_id", "live")
        self.fake("ram_boot")
        self.fake("target", "a" * 64)
        self.fake("checksum", r.SPEC["sha256"])
        self.fake("image")
        self.fake("log_until", ["boot copy <nil>", "recovery copy <nil>", "test result <nil>", "exit 0"])
        r.prepare(folder, firmware, "reader")
        self.assertEqual([x.args[0].name for x in r.ram_boot.call_args_list], [r.PROBE, r.ANDROID])
        self.assertTrue((folder / "session.json").exists())
        self.assertEqual(r.load_state(folder)["uid"], 10123)
        self.assertFalse(any("request" in str(x) for x in r.shell.call_args_list))

    def test_wrong_firmware(self):
        firmware = self.out / "unknown.zip"
        firmware.write_bytes(b"unknown")
        self.fake("shell", "")
        self.fake("adb")
        with self.assertRaises(RuntimeError):
            r.prepare(self.out / "new", firmware, "reader")
        r.adb.assert_not_called()

    def test_changed_maintenance_file(self):
        self.fake("verify_backup")
        self.fake("target", self.state["target"])
        self.state["hashes"] = {name: "expected" for name in r.FILES}
        self.fake("checksum", side_effect=lambda p: "different" if p.name == r.MAINT else "expected")
        (self.out / "session.json").write_text(r.json.dumps(self.state))
        with self.assertRaisesRegex(RuntimeError, "Changed file"):
            r.load_state(self.out)

    def test_controller_bytes(self):
        self.fake("shell", "package:/data/app/local.tolino.tunnel-1.apk")
        self.fake("adb", side_effect=lambda *a: Path(a[-1]).write_bytes(b"installed"))
        r.verify_controller(r.sha(b"installed"))
        with self.assertRaisesRegex(RuntimeError, "signed build"):
            r.verify_controller(r.sha(b"changed"))
        r.shell.return_value = "package:/data/other.apk"
        with self.assertRaisesRegex(RuntimeError, "APK path"):
            r.verify_controller("unexpected")

    def test_changed_controller_blocks_write(self):
        self.simulate()
        r.verify_controller.side_effect = RuntimeError("replaced")
        with self.assertRaisesRegex(RuntimeError, "replaced"):
            r.change(self.out, "reader", False)
        r.ram_boot.assert_not_called()
        r.shell.assert_not_called()

    def test_usb_location(self):
        cmd = self.fake("command", "PCIROOT(0)#USBROOT(0)#USB(3)\nACPI(1)")
        self.assertEqual(r.usb_port(), "PCIROOT(0)#USBROOT(0)#USB(3)")
        for output in ("", "ACPI(1)", "A#USBROOT(0)#USB(3)\nB#USBROOT(0)#USB(4)"):
            cmd.return_value = output
            with self.assertRaises(RuntimeError):
                r.usb_port(True)

    def test_fastboot_transition(self):
        self.fake("checksum", "ok")
        self.fake("devices", "reader")
        self.fake("wait_for")
        port = self.fake("usb_port")
        run = self.fake("command")
        for location, count in (("other", 1), ("same", 2), ("same", 1)):
            port.side_effect = ["same", location]
            units = "unit\tfastboot\n" * count
            run.side_effect = ["", units, "List of devices attached", units, ""]
            run.reset_mock()
            if location == "same" and count == 1:
                r.ram_boot(Path("test.img"), "ok", "device", "reader")
                self.assertEqual(run.call_args.args[:2], ("fastboot", "boot"))
            else:
                with self.assertRaises(RuntimeError):
                    r.ram_boot(Path("test.img"), "ok", "device", "reader")
                self.assertFalse(any("boot" in c.args for c in run.call_args_list))

"""Windows host workflow for one stock E80K00. All generated files stay local."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import time
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SPEC = json.loads((ROOT / "devices/tolino-epos-2/16.1.0/device.json").read_text())
OTA = "tolino-1610-os44.zip"
APP = "local.tolino.tunnel"
PROBE = "tolino-1610-probe.img"
ANDROID = "tolino-1610-android.img"
MAINT = "tolino-maintenance.img"
BACKUPS = ("tolino-boot.bin", "tolino-recovery.bin")
FILES = (*BACKUPS, ANDROID, MAINT, "TolinoTunnel.apk")


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def checksum(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def command(*args, capture=True, timeout=60):
    result = subprocess.run(args, cwd=ROOT, timeout=timeout, check=True,
                            stdout=subprocess.PIPE if capture else None,
                            text=True, errors="replace")
    return (result.stdout or "").replace("\r", "").strip()


def adb(*args):
    return command("adb", "-d", *args)


def shell(line):
    return adb("shell", line)


def devices(mode):
    rows = [s.split() for s in command("adb", "devices").splitlines()[1:] if s.strip()]
    require(len(rows) == 1 and rows[0][1:] == [mode],
            "Connect just one authorized reader in " + mode + " mode.")
    return sha(rows[0][0].encode())


def check_android(expected=None):
    identity = devices("device")
    require(expected is None or identity == expected, "Reader identity changed.")
    for key, prop in (("hardware", "ro.hardware"), ("build", "ro.build.display.id"),
                      ("abi", "ro.product.cpu.abi"), ("sdk", "ro.build.version.sdk")):
        require(shell("getprop " + prop) == SPEC[key], "Unsupported " + prop)
    require(shell("getprop sys.boot_completed") == "1", "Wait for Android to finish starting.")
    level = re.search(r"\blevel:\s*(\d+)", shell("dumpsys battery"))
    require(level and int(level[1]) >= 70, "Charge the reader to at least 70% for this workflow.")
    require("UsbStorageActivity" not in shell("dumpsys window windows | grep mCurrentFocus"),
            "Safely eject USB storage and return to the launcher.")
    require(shell("ls /dev/tun") == "/dev/tun", "Missing TUN device.")
    print("Matched Epos 2 firmware, USB debugging, TUN and battery checks.")
    return identity


def after_boot(identity):
    # Some readers immediately export the storage volume on USB startup.
    if "UsbStorageActivity" in shell("dumpsys window windows | grep mCurrentFocus"):
        input("Safely eject the reader volume in Windows. Press Enter at the launcher.")
    check_android(identity)


def app_uid():
    found = re.findall(r"\buserId=(\d+)\b", shell("dumpsys package " + APP))
    require(len(found) == 1 and 10000 <= int(found[0]) <= 19999, "Unexpected Android app UID.")
    return int(found[0])


def boot_id():
    value = shell("cat /proc/sys/kernel/random/boot_id")
    require(re.fullmatch(r"[a-f0-9-]{36}", value), "Cannot identify current boot.")
    return value


def disconnected():
    routes = shell("cat /proc/net/dev")
    require("Inter-" in routes and "wgtolino:" not in routes,
            "Disconnect Tolino Tunnel before proceeding.")


def confirm(message, word):
    require(input(message + "\nType " + word + " to proceed: ").strip() == word, "Cancelled.")


def usb_port(fastboot=False):
    # Compare physical USB parent devices, not ADB interfaces or unreliable
    # bootloader serials. Only the location path leaves PowerShell.
    hardware = "18D1&PID_0D02" if fastboot else "1F85&PID_6052"
    script = r"""
$ErrorActionPreference = 'Stop'
$devices = @(Get-PnpDevice -PresentOnly | Where-Object {
    $_.InstanceId -like 'USB\VID_HARDWARE\*'
})
if ($devices.Count -ne 1) {throw 'Expected one matching USB parent device.'}
(Get-PnpDeviceProperty -InstanceId $devices[0].InstanceId -KeyName DEVPKEY_Device_LocationPaths).Data
""".replace("HARDWARE", hardware)
    paths = command("powershell.exe", "-NoProfile", "-Command", script, timeout=12)
    ports = [p for p in paths.upper().splitlines() if "#USBROOT(" in p and "#USB(" in p]
    require(len(ports) == 1, "Cannot identify a unique Windows USB port.")
    return ports[0]


def verify_controller(expected):
    # The local APK has passed apksigner verification. Comparing every byte
    # also rejects a different signed build. Only the package is pulled.
    path = shell("pm path " + APP)
    require(re.fullmatch(r"package:/data/app/local\.tolino\.tunnel-[0-9]+\.apk", path),
            "Unexpected controller APK path.")
    with tempfile.TemporaryDirectory() as tmp:
        apk = Path(tmp) / "installed.apk"
        adb("pull", path.removeprefix("package:"), str(apk))
        require(checksum(apk) == expected, "Installed APK differs from the verified signed build.")


def ram_boot(path, digest, mode, identity):
    require(checksum(path) == digest, "RAM image changed.")
    require(not command("fastboot", "devices"), "Disconnect other Fastboot devices.")
    require(devices("device") == identity, "Unexpected reader before RAM boot.")
    port = usb_port()
    print("Save your work. Power off normally with USB attached. From off, hold Power")
    print("for about 40 seconds. Release when Fastboot appears. Leave USB connected.", flush=True)
    deadline = time.monotonic() + 240
    while time.monotonic() < deadline:
        lines = command("fastboot", "devices").splitlines()
        if lines:
            require(len(lines) == 1 and lines[0].split()[-1] == "fastboot",
                    "Expected exactly one Fastboot device.")
            require(not command("adb", "devices").splitlines()[1:], "Unexpected ADB device.")
            print("Release Power now.", flush=True)
            require(checksum(path) == digest, "RAM image changed during wait.")
            require(usb_port(fastboot=True) == port, "Fastboot appeared on a different USB port.")
            require(len(command("fastboot", "devices").splitlines()) == 1,
                    "Fastboot enumeration changed.")
            command("fastboot", "boot", str(path), capture=False, timeout=12)
            break
        time.sleep(0.25)
    else:
        raise RuntimeError("Fastboot window missed. No write requested.")
    wait_for(mode, identity)


def wait_for(mode, identity):
    deadline = time.monotonic() + 180
    while time.monotonic() < deadline:
        time.sleep(2)
        rows = command("adb", "devices").splitlines()[1:]
        if not rows or rows[0].endswith("offline") or (
                mode == "device" and rows[0].endswith("recovery")):
            continue
        require(devices(mode) == identity, "Unexpected reader after boot.")
        if mode == "recovery" or shell("getprop sys.boot_completed") == "1":
            return
    raise RuntimeError("Timed out waiting for " + mode)


def log_until(path, marker, seconds=90):
    # The minimal recovery has shell builtins, but no cat executable.
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        text = shell('while read line; do echo "$line"; done < ' + path)
        lines = [line.strip() for line in text.splitlines() if line.strip()]
        require(not any(line.startswith("STOP") or line == "EXPIRED" for line in lines),
                "Maintenance stopped. Inspect " + path)
        if any(line.startswith(marker) for line in lines):
            return lines
        time.sleep(1)
    raise RuntimeError("Timeout. Leave USB connected and inspect " + path)


def verify_backup(out):
    for name, kind in zip(BACKUPS, ("boot", "recovery")):
        path = out / name
        require(path.stat().st_size == SPEC[kind]["size"] and checksum(path) == SPEC[kind]["sha256"],
                "Unexpected " + kind + " partition. Only the exact stock layout is supported.")


def target(out):
    data = (out / ANDROID).read_bytes()
    require(4026368 < len(data) <= SPEC["boot"]["size"], "Unexpected Android image size.")
    digest = sha(data.ljust(SPEC["boot"]["size"], b"\0"))
    require(digest != SPEC["boot"]["sha256"] and digest == (out / "target.sha256").read_text().strip(),
            "Target digest mismatch.")
    return digest


def build(out, script, *args):
    command("powershell.exe", "-NoProfile", "-File", str(ROOT / "tools" / (script + ".ps1")),
            "-OutDir", str(out), *args, timeout=900, capture=False)


def image(out, kind):
    command(sys.executable, "-B", str(ROOT / "tools/build-image.py"), str(out),
            "--" + kind, capture=False)


def prepare(out, firmware, identity):
    require(shell("getprop init.svc.tolino_wg") == "", "Existing service detected. Stock installs only.")
    require(not shell("pm path " + APP).startswith("package:"), "Existing app detected. Preserve its signing key and profile.")
    require(not out.exists(), "Use a fresh private output directory. Existing files are never replaced.")
    require(firmware and checksum(firmware) == SPEC["sha256"], "Supply the exact signed OS44 ZIP.")
    out.mkdir(parents=True)
    shutil.copyfile(firmware, out / OTA)
    adb("pull", "/system/etc/security/otacerts.zip", str(out / "tolino-ota.zip"))
    build(out, "verify-ota")
    build(out, "build-app")
    signed = checksum(out / "TolinoTunnel.apk")
    check_android(identity)
    require("Success" in adb("install", str(out / "TolinoTunnel.apk")), "APK installation failed.")
    verify_controller(signed)
    uid = app_uid()
    build(out, "build-service", "-AppUid", str(uid))
    image(out, "probe")
    image(out, "android")
    digest = target(out)
    android_hash = checksum(out / ANDROID)
    check_android(identity)
    print("First RAM boot: back up the two original partitions and test TUN.")
    ram_boot(out / PROBE, checksum(out / PROBE), "recovery", identity)
    lines = log_until("/dev/tolino-test.log", "exit ")
    for expected in ("boot copy <nil>", "recovery copy <nil>", "test result <nil>", "exit 0"):
        require(expected in lines, "Backup or TUN probe failed. Reboot normally.")
    for name in BACKUPS:
        adb("pull", "/dev/" + name, str(out / name))
    verify_backup(out)
    print("Both backups match the supported stock partitions. Rebooting to Android.")
    adb("reboot")
    wait_for("device", identity)
    after_boot(identity)
    require(app_uid() == uid, "App UID changed.")
    print("Second RAM boot: test the service. No partition write.")
    ram_boot(out / ANDROID, android_hash, "device", identity)
    verify_service(identity, uid)
    test_boot = boot_id()
    require(checksum(out / ANDROID) == android_hash and target(out) == digest, "Test image changed.")
    build(out, "build-maintenance", "-Digest", digest)
    image(out, "maintenance")
    require(checksum(out / "TolinoTunnel.apk") == signed, "Local signed APK changed.")
    verify_controller(signed)
    state = {"identity": identity, "boot": test_boot, "uid": uid, "target": digest,
             "hashes": {name: checksum(out / name) for name in FILES}}
    (out / "session.json").write_text(json.dumps(state, indent=2))
    print("Temporary boot ready. Keep this folder private and back it up:", out)
    print("Test the VPN and Wi-Fi recovery. Disconnect, then run -Commit in this same boot.")


def verify_service(identity, uid):
    after_boot(identity)
    for _ in range(15):
        if shell("getprop init.svc.tolino_wg") == "running":
            break
        time.sleep(1)
    require(app_uid() == uid and shell("getprop init.svc.tolino_wg") == "running",
            "Unexpected app UID or service state.")


def load_state(out):
    state = json.loads((out / "session.json").read_text())
    verify_backup(out)
    require(target(out) == state["target"], "Unexpected target.")
    for name in FILES:
        require(checksum(out / name) == state["hashes"][name], "Changed file: " + name)
    return state


def change(out, identity, restore):
    state = load_state(out)
    require(state["identity"] == identity, "This backup belongs to another reader.")
    if not restore:
        verify_service(identity, state["uid"])
        require(boot_id() == state["boot"], "The tested RAM boot has ended.")
        confirm("Confirm the offline test, VPN traffic, DNS, disconnect and rollback backup.", "TESTED")
        verify_controller(state["hashes"]["TolinoTunnel.apk"])
        require(app_uid() == state["uid"], "Controller UID changed before commit.")
    disconnected()
    current, wanted = SPEC["boot"]["sha256"], state["target"]
    if restore:
        current, wanted = wanted, current
    ram_boot(out / MAINT, state["hashes"][MAINT], "recovery", identity)
    log = "/dev/bootcheck.log"
    ready = ["READY " + current]
    require(log_until(log, "READY ") == ready, "Unexpected boot partition. No write.")
    confirm("Writing boot can leave the reader unable to start. Keep power and USB connected.",
            "RESTORE" if restore else "INSTALL")
    require(devices("recovery") == identity and log_until(log, "READY ") == ready,
            "Reader or maintenance state changed.")
    request = "restore-stock" if restore else "install-verified"
    shell("echo " + request + " > /dev/tolino/request")
    lines = log_until(log, "exit ")
    require(lines == ready + ["WRITING " + wanted, "VERIFIED " + wanted, "exit 0"],
            "Write was not verified. Do not reboot. Inspect the maintenance log.")
    print("Partition readback verified. Starting normal Android.")
    adb("reboot")
    wait_for("device", identity)
    if restore:
        require(shell("getprop init.svc.tolino_wg") == "", "Service still present.")
        print("Stock boot restored. The app and its private profile are still installed.")
    else:
        verify_service(identity, state["uid"])
        print("Service started after normal boot. Connect manually for the final test.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=["check", "temporary", "commit", "restore"])
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--firmware", type=Path)
    args = parser.parse_args()
    require(os.name == "nt" and sys.version_info >= (3, 11), "Use native Windows Python 3.11+.")
    out = args.out.resolve()
    require(not out.is_relative_to(ROOT), "Choose a private location outside the source tree.")
    for tool in ("adb", "fastboot"):
        require(shutil.which(tool), "Missing " + tool)
    os.environ["GOTOOLCHAIN"] = "local"
    identity = check_android()
    if args.mode == "check":
        usb_port()
        require(shell("getprop init.svc.tolino_wg") == "", "Existing service detected. Stock installs only.")
        require(not shell("pm path " + APP).startswith("package:"), "Controller already installed.")
        print("Read-only preflight complete. Partition contents are checked during the backup.")
    elif args.mode == "temporary":
        require(command("go", "version").startswith("go version go1.23.12 windows/amd64"),
                "Use Go 1.23.12 for Windows x64.")
        prepare(out, args.firmware, identity)
    else:
        change(out, identity, args.mode == "restore")


if __name__ == "__main__":
    try:
        main()
    except (RuntimeError, OSError, subprocess.SubprocessError, ValueError, KeyError) as error:
        sys.exit("Stopped: " + str(error))

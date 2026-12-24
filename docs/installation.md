# Install on a stock Tolino Epos 2

**Experimental Windows workflow.** The individual operations have worked on the supported hardware. The combined installer has only been exercised in parts and with simulated device responses. Start with a reader you can recover. Existing modified installations need a separate migration plan.

## Before connecting

- Check the exact [tested build](../README.md). Back up books, annotations and settings separately. The installer saves only boot and recovery.
- Prepare the [host tools](building.md). Obtain the [official OS44 firmware ZIP](https://download.pageplace.de/ereader/16.1.0/OS44/update.zip) and keep it outside the checkout. The installer uses it locally to construct images. Do not put the ZIP on the reader.
- Use a trusted PC and a reliable data cable. Charge the reader to at least 70% for this procedure. Disconnect any other ADB or Fastboot devices. Keep the same cable and USB port throughout. Windows must expose the physical USB location through Get-PnpDevice and Get-PnpDeviceProperty.
- The reader must already expose developer options and authorize USB debugging. Check `adb devices` for one entry in state `device`. The steps to unlock developer options on an untouched reader have not been independently verified here.
- Safely eject the Tolino storage volume in Windows. Leave USB attached. Wait for the launcher. Run the following commands at the repository root.

## 1. Check without installing

```powershell
.\install.ps1 -CheckOnly
```

This reads Android properties, battery state, USB activity and the TUN device. It cannot verify partition contents from the normal shell. A successful check alone is not clearance to write boot.

## 2. Try a temporary boot

```powershell
.\install.ps1 -Temporary -Firmware "$HOME\Downloads\update.zip"
```

Use the actual path of the downloaded ZIP. The default private working directory is `%LOCALAPPDATA%\TolinoTunnel\Epos2`. Choose a new directory with `-OutDir` if needed and pass the same path to every later command. Keep it outside cloud sync and the source tree.

This phase **installs the Android app** and makes two RAM boots. It leaves boot and recovery partitions unchanged. The installer checks the ZIP digest and the signature against the reader's OTA certificate, installs a locally signed app, compares the installed APK with the verified build, reads its assigned UID and builds the service for it.

For each RAM boot, wait for the installer prompt. Power off normally with USB attached. From fully off, hold Power for about 40 seconds. Release as soon as the PC reports Fastboot. This reader exposes Fastboot only briefly. Let the script issue the boot command. Never flash the backup or maintenance image.

1. The backup probe copies the original partitions into RAM and exercises a peerless WireGuard interface. The PC downloads both copies and checks sizes and SHA-256 digests. The reader reboots normally. Eject USB storage again if prompted.
2. The Android test image starts the service from RAM. The installer checks the app UID and service state, simulates installation and restoration in a PC file, and builds a matching maintenance image.

Keep the entire working directory, including `session.json`, and a second private copy on independent storage. Save the [signing directory](building.md) separately.

## 3. Verify before deciding

- Open Tolino Tunnel and tap **Run offline test** while disconnected. Turn Wi-Fi off for the synthetic DNS test. With Wi-Fi up, the test only checks WireGuard. Re-enable Wi-Fi for the live test.
- [Import and connect](configuration.md). Check a fresh handshake, a known private address and a private DNS name. Verify the resource from the app you intend to use.
- Sleep and wake the reader, let Wi-Fi reconnect and repeat the check. Disconnect and confirm ordinary Wi-Fi DNS works.

To stop here, disconnect and reboot. The stock boot image remains in place. The APK and imported profile remain until removed. The installer deliberately refuses a permanent write after this test boot ends. See [recovery](recovery.md) before repeating the procedure.

## 4. Optional permanent installation

From the same tested boot, with the tunnel disconnected and USB storage ejected, run the following command.

```powershell
.\install.ps1 -Commit
```

Type `TESTED` only after completing the checks and saving the recovery folder. Follow the third RAM boot prompt. The helper checks the partitions and both reconstructed images. Type `INSTALL` only if ready to write boot. The helper expires after ten minutes.

Leave power and USB connected. The helper writes the ramdisk, synchronizes it, then writes the header and verifies the entire partition. This operation is not atomic. After verified readback the host reboots the reader. Confirm Android starts, ADB works and Tolino Tunnel can connect again. If verification fails, follow the [recovery guide](recovery.md).

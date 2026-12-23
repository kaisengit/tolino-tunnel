# Return to stock boot

This procedure applies only to a successful installation made by this checkout's guided installer. It depends on the matching private folder. It cannot restore an unrelated modified reader.

## Before writing

Keep the entire installation folder and a second copy, including the original partition files, tested Android image, target digest, maintenance image, APK and session record. Protect the signing directory separately. The two partition backups do not include books or app data.

If a temporary test fails before any write, reboot normally. For a fresh attempt, preserve the previous output, remove the test app only after securing any imported profile, and use a new `-OutDir`. Reinstalling can change the UID. Never reuse an image compiled for a different UID.

## Restore an installed reader

1. Disconnect the VPN and confirm normal Android and ADB are working. Charge the reader and safely eject USB storage.
2. From the repository root run `.\uninstall.ps1`. Supply the original `-OutDir` if you changed it.
3. Follow the power-button prompt. The program temporarily boots the matching maintenance environment. It checks the original recovery partition, installed boot digest and reconstructed stock image.
4. Type `RESTORE` to replace boot. Keep USB connected until full readback succeeds and Android restarts.
5. The host checks that the service is gone. Confirm ordinary networking works. Remove the KOReader plugin and uninstall Tolino Tunnel separately if desired. Uninstalling removes its private profile.

## Unexpected state

Before issuing a write, the maintenance helper waits for an explicit request. A mismatch or cancellation at that point leaves the partition untouched. Normal reboot exits the RAM environment.

If communication stops **after the write request**, keep power connected. Do not retry or reboot blindly. The helper attempts stock restoration on a write error. It needs a complete verification even if that fallback succeeds. The recovery shell has limited commands. Read its log from Windows PowerShell using the following command.

```powershell
adb -d shell 'while read line; do echo "$line"; done < /dev/bootcheck.log'
```

Look for `VERIFIED` with the expected padded partition SHA-256 followed by `exit 0`. A raw Android image hash differs from the partition hash. The helper never writes the kernel region or recovery. A power failure during the ramdisk or header write can still prevent startup.

The guided restore requires Android to boot. An interrupted or unidentified image needs separate diagnosis. Preserve the private files and log. Do not bypass the digest checks, flash the maintenance image or use another reader's backup.

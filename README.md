# Tolino Tunnel

Use WireGuard on a **Tolino Epos 2** to reach a private ebook library from KOReader or another Android app. The reader runs the tunnel itself. Once installed, it needs no PC for everyday use.

**Experimental source release.** Earlier builds of the app and service have run on one reader. The new route cleanup has automated tests and still needs a live tunnel test. The new Windows installer has passed local builds and simulations. A complete installation and restore using these scripts on a stock reader still need hardware testing. Installing the APK alone cannot start a tunnel.

| Profile | Edit settings | Connected |
| :---: | :---: | :---: |
| [![Disconnected profile](docs/images/disconnected.png)](docs/images/disconnected.png) | [![Profile editor](docs/images/editor.png)](docs/images/editor.png) | [![Connected status and handshake time](docs/images/connected.png)](docs/images/connected.png) |

Captured on a Tolino Epos 2 with a disposable profile and simulated network status. Select any screenshot for the full-size view.

The optional [KOReader footer](koreader/README.md) shows a key at the right when the plugin detects tunnel routes. Check the handshake in the app to confirm recent peer contact.

![KOReader reading footer with the key indicator](docs/images/footer.png)

## Is my reader supported?

| Check | Tested configuration |
| --- | --- |
| Reader | Tolino Epos 2, hardware `E80K00` |
| Firmware | 16.1.0, build `KOT49H.120779.b5779db` |
| Platform | Android 4.4.2 (API 19), Linux 3.0.35, ARMv7 |
| Installation host | Windows x64, Windows PowerShell, ADB and Fastboot |

The installer accepts only the stock partition layout and digests for this build. Firmware 16.2.0 and other models are untested. Do not change the checks to force a match.

## Start here

1. Read the [installation guide](docs/installation.md) and [recovery plan](docs/recovery.md). Run `.\install.ps1 -CheckOnly` before preparing a build.
2. Build locally, verify the original partitions and try the service in RAM. A permanent installation is optional.
3. [Import a profile](docs/configuration.md) and check a private resource. Add the [KOReader plugin](koreader/README.md) if you want an indicator and a shortcut to the app.

**A failed boot write can leave the reader unable to start.** Keep a private copy of the complete recovery folder and a working Fastboot connection. No firmware or boot images are distributed here.

## Everyday use

- Connect a single WireGuard peer, edit non-secret settings and check the last handshake in local time.
- Route selected networks and optionally use private DNS across Android apps.
- Resume after Wi-Fi returns. After a reboot, tap **Connect** once.
- See an optional route indicator in KOReader. The plugin never handles keys.

There is **no kill switch**. Traffic can leave over Wi-Fi while reconnecting or along more specific local routes. The privileged service runs on a legacy operating system. Read the [security notes](SECURITY.md) and [open review findings](docs/security-review.md) before trusting it with a network.

## Project guide

[How it works](docs/architecture.md) · [Build and test](docs/building.md) · [Troubleshooting](docs/troubleshooting.md) · [Changes](CHANGELOG.md)

The Android controller lives in `app/`, the network service in `service/` and the PC and maintenance utilities in `tools/`. The [device definition](devices/tolino-epos-2/16.1.0/device.json) records the verified firmware and partition fingerprints.

Independent project. No affiliation with Tolino or WireGuard. See [license](LICENSE) and [third-party notices](NOTICES.md).

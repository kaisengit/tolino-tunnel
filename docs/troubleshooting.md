# Troubleshooting

| Symptom | Check |
| --- | --- |
| No device or multiple devices | Use a data cable and one authorized reader. Confirm `adb devices` shows one device. Eject Windows storage while leaving USB connected. |
| Fastboot window missed | The physical power sequence worked on the tested reader. ADB reboot to bootloader returned to Android. Check the Fastboot driver separately. Do not use flash commands. |
| Firmware, partition or signer mismatch | Stop. Confirm the exact model and build. Never copy a digest from an unexpected image into the checks. |
| Service unavailable | Wait for Android startup, then tap **Refresh status**. The APK depends on the boot service and matching UID. Rebooting after a temporary test returns to stock. |
| Cannot resolve endpoint | Join working Wi-Fi and use **Check endpoint**. The VPN DNS server is unavailable until after connection. |
| Waiting for handshake | Send traffic to an allowed private destination. Check the server's peer settings and UDP reachability. |
| Idle or stale | Refresh after requesting a private resource. Keepalives and handshakes run on separate schedules. |
| Route cleanup pending | The tunnel is down. Retry **Disconnect**. If the route cannot be verified, restart the reader. A reboot ends a temporary test. |
| DNS restore pending | The tunnel is down. Traffic can use Wi-Fi directly. Retry **Disconnect** once. If it persists, restart the reader normally, wait for Wi-Fi and reconnect. Verify a private name before resuming use. A reboot ends a temporary RAM test. |
| VPN DNS lost | Android restarted its network service. Disconnect and reconnect, then check a private hostname. |
| Private DNS gives a public answer | Ensure the numeric VPN DNS address is inside allowed IPs. Check whether the app caches results or uses its own resolver. |
| Wi-Fi returns but private traffic fails | Disconnect, wait for working Wi-Fi, then reconnect. Confirm the endpoint route and recent handshake. |
| A site works over VPN elsewhere but fails in the stock browser | Test the same private host with a compatible client. The stock browser and TLS stack can fail on modern sites even with working routes and DNS. |
| KOReader indicator remains visible | The plugin checks route presence when the bar redraws. Open Tolino Tunnel and inspect the handshake. |
| Unexpected state after a write request | Keep power connected. Follow the [recovery instructions](recovery.md). |

## What to report

Include the device model, firmware build, app and service versions, which phase failed and the exact redacted error. State whether a private IP works and whether a private name resolves. Omit the IP and hostname themselves. Never attach a profile, unfiltered log, session folder, backup or screenshot containing network details.

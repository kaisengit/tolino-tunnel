# How Tolino Tunnel works

The tested firmware lacks the VPN consent package referenced by its Android framework. It does provide a usable TUN device. A dedicated service can configure it while the Android app runs under a normal application UID.

## Connection path

1. The Android app imports and validates a single-peer profile. At connect time it resolves the peer endpoint using the current Wi-Fi resolver.
2. The app connects to a local Unix socket. It checks the peer UID. The service checks the caller UID and ownership of the app data directory. Only a fixed set of service commands is supported.
3. The service opens `/dev/tun` as `wgtolino` and runs wireguard-go. A host route keeps the endpoint reachable over Wi-Fi if allowed IPs include it.
4. The service splits each default route into two halves. More specific routes can still win. A selected DNS server gets a host route when necessary.
5. For profile DNS the service uses KitKat netd to set DNS on the tunnel and select it for the primary Android user. The UID-range mapping matters because setting the default interface alone produced public answers for a private name on this reader.
6. Disconnect restores Wi-Fi DNS, closes the engine, releases unused Go memory and removes the endpoint exception. If DNS restoration is pending, retry Disconnect.

## Wi-Fi recovery

The first connection after a reboot is manual. A successful connection records the current boot ID. Android connectivity broadcasts trigger bounded recovery attempts for that session. The app checks whether the endpoint exception disappeared after sleep and rebuilds the tunnel when needed. It has no permanent polling loop or wake lock. Missing a broadcast can still leave the route stale.

## Memory

With 128-packet batches, the synthetic test on the Epos 2 measured 68.5 MiB of resident memory after nine start/stop cycles. With eight-packet batches and memory reclamation on shutdown, the same test ended near 4.5 MiB. A separate light-traffic test after normal boot measured about 2.75 MiB. These results depend on workload and do not establish peak throughput, battery life or a memory cap.

## Boot and recovery

The PC builds temporary images from the exact firmware archive. The backup probe copies boot and recovery to RAM. The Android image keeps the stock kernel and adds the service to the ramdisk. The installer binds the maintenance helper to the padded digest of the tested image. The helper also checks block devices, sizes, mount state and recovery hash. Its only supported transitions are stock to that tested image and back.

The layout is specific to the [supported build](../devices/tolino-epos-2/16.1.0/device.json). Adding hardware requires independent verification of firmware, layout, early boot behavior, recovery, Android permissions and routing. A changed JSON definition alone cannot establish compatibility.

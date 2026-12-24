# Security review

**Release decision for v0.7.3-alpha.1**

Publish experimental source only. The project accepts the legacy runtime, root packet processing, non-atomic writes, UID-based runtime trust and lack of a kill switch for this limited release. Keep firmware, boot images, signing keys and APKs local. A stable installer needs independent review and stock installation and recovery tests on spare hardware.

## Scope and evidence

Internal review of the Android controller, Go service, KOReader integration (0.6), Windows host scripts, boot probe, maintenance helper, release files and CI. The review used the staged source, synthetic profiles, simulated installation states, local build outputs and a local Go advisory database. No user profile was inspected. The new installer was not used to write the reader.

This is a code and dependency review. It does not certify the operating system, kernel, firmware, WireGuard implementation or hardware. An independent reviewer should examine the installation and root-service boundaries before a stable release.

## Priorities

### 1. Privileged networking on an unsupported runtime — high

[The service](../service/service.go) runs as root for its entire lifetime, including packet processing. The app can only request a fixed set of operations. The underlying operating system and runtime still matter if network processing fails.

The build uses Go 1.23.12 on Linux 3.0.35. This Go branch is outside the [support window](https://go.dev/doc/devel/release). [Go 1.24 requires Linux 3.2](https://go.dev/doc/go1.24), so changing the version alone is unsafe.

**Release criterion.** Document a maintainable patching strategy for this platform or limit the project to experimental use. Evaluate running packet processing under a separate unprivileged identity with a narrow helper for TUN, routes and DNS. Verify actual privileges, reconnect behavior and failure cleanup on hardware. Until then use a dedicated peer restricted at the server to the required hosts and ports.

### 2. Device selection and boot recovery — high impact

[The host](../tools/reader.py) verifies the Android identity and checks the identity again after RAM boot. Before each RAM boot it checks the Windows USB location of the Android parent device, requires one Fastboot device on the same port and rejects ambiguous transitions. This reduces wrong-device risk. A different reader substituted on the same port could still pass. The bootloader serial varied on the tested reader. The maintenance service independently rejects unexpected boot and recovery contents before a write.

[The writer](../tools/maintenance/image.go) synchronizes the ramdisk, writes the header last and reads the result back. A power loss can still leave an intermediate state. The guided restore starts from working Android and accepts only the exact installed digest. It cannot restore an interrupted image. The probe backs up boot and recovery only.

**Release criterion.** Windows location data matched a previous Fastboot connection on the test PC. Simulations reject wrong ports and extra devices. Repeat the full transition with the new installer on hardware. Validate the guided stock-to-test-to-install-to-stock flow on a spare supported reader. Demonstrate a documented recovery path for interruptions using disposable fixtures before any hardware recovery exercise. Use one reader, a trusted PC and stable power.

### 3. Authorization depends on an Android UID — high impact, conditional

[The socket handler](../service/service.go) checks peer credentials, app directory type and ownership. [The controller](../app/src/WifiRecovery.java) checks the service UID. These checks restrict access while the intended app owns its identity. They do not prove that the installed package was signed by the expected signer. Reinstallation, factory reset or UID reuse can break the assumption. Reusing the UID alone is insufficient if the expected app directory is missing.

**Implemented for installation.** The host compares the installed package byte for byte with the locally signed and verified APK after installation, after RAM testing and before entering maintenance for a permanent install. It also checks the UID. This assumes a trusted PC and session directory. The running service cannot independently detect a later signer change.

**Remaining work.** Bind enrollment to a durable controller identity and fail closed on replacement. Exercise reinstall, signer change and reset scenarios. Restore stock before uninstalling the app. Keep an independently protected copy of the signing key.

### 4. Profile and signing material — medium

[The importer](../app/src/Main.java) reads profiles from shared storage. On this Android version, [other apps with storage access](https://developer.android.com/privacy-and-security/risks/sensitive-data-external-storage) may be able to read a copy before removal. A profile also defines the peer and DNS policy. Trust the file's origin. The app uses private preferences without extra encryption, disables Android backup and omits keys from its editor. Normal UI screenshots still reveal network details.

[The APK builder](../tools/build-app.ps1) uses Windows DPAPI for new signing passwords and rejects legacy plaintext files. Two disposable builds reused the same key. Processes running as the same Windows account can still obtain the password. See [backup and migration](building.md). The default installation folder also contains backups and local build artifacts. A local manifest can detect accidental changes but cannot authenticate files against someone with write access to the folder.

**Recommendation.** Prefer a private import channel, minimize shared-storage lifetime and verify peer identity before connecting. Separate distribution signing from local builds. Restrict signing directory access and keep its backup off shared storage. Never publish real profiles or unreviewed screenshots.

### 5. DNS and route cleanup — medium

[DNS restoration](../service/dns.go) tracks pending resolver cleanup. The [endpoint cleanup](../service/endpoint.go) checks the host route, removes only the saved destination, gateway, device and metric combination, and verifies absence. A failed check keeps cleanup pending and blocks a new connection. An identical route recreated by another process is indistinguishable. A service crash can also lose the in-memory state needed for cleanup. Neither Wi-Fi recovery nor the KOReader route icon establishes leak protection.

**Observed failure.** After a system watchdog restart, Android's network daemon was newer than the running tunnel service. The tunnel interface was absent, ordinary Wi-Fi worked and repeated disconnects left DNS cleanup pending. A normal reboot and reconnect restored private DNS. [KitKat's resolver](https://android.googlesource.com/platform/bionic/+/android-4.4.2_r1/libc/netbsd/resolv/res_cache.c) returns an error when removing a missing mapping. This is consistent with the symptom. The exact device reply and the cause of the watchdog event are unknown.

The [source change](../service/resolver_state.go) tracks the daemon PID and start time. A confirmed replacement retires stale state without clearing the new daemon's mappings. Unknown ownership blocks cleanup. Tests simulate replacement, PID reuse and partial failures. A temporary boot on the tested reader confirmed that the service could identify the daemon, apply private DNS and disconnect cleanly. The same image passed permanent partition readback and normal startup using the device-specific upgrade helper. The original watchdog event was not deliberately reproduced. The stock installer remains untested on hardware. Process checks and resolver commands are separate operations, so a restart during a command can still require a reboot.

**Recommendation.** Simulations cover absent, changed and persistent routes and failed lookups. Test deletion on a live tunnel before relying on it, including route changes, partial resolver errors, reboot and service termination. Confirm private DNS before and normal DNS after a session. Never remove unrelated routes as a cleanup shortcut.

### 6. Build and CI trust — medium

Go dependencies are pinned and verified. The firmware archive must match the pinned digest and pass the OTA signature check. Local build tools and the reader certificate archive are trusted inputs. The workflow pins GitHub Actions to release commit hashes. Its token is read-only and the test job uses a disposable signer.

**Monitoring.** Dependabot proposes weekly GitHub Actions updates. Routine Go version PRs are disabled to preserve Go 1.23 compatibility. Dependabot alerts and security PRs are managed separately in repository settings. Review security fixes against the pinned toolchain before merging. The [Go advisory workflow](../.github/workflows/advisories.yml) runs weekly and on demand for the Linux ARM target. A single finding for GO-2026-4971 with its reviewed Windows-only description produces a notice on Linux ARM. Other reachable findings and scanner errors fail the check. Review failed runs and check platform applicability. Keep updates manual because of kernel and memory constraints. The scan does not exercise the build overlay, vendor software or hardware.

**Recommendation.** Review pinned action revisions before updating them, keep signing credentials out of pull requests and verify tool downloads. A source scan cannot establish that all personal information has been removed. Review every staged file and every image before publishing.

## Dependabot assessment for the pinned Go modules

The 16 alerts on `go.mod` apply to packages absent from the reader and host dependency graphs. The table maps the reviewed alerts to the [Go vulnerability database](https://pkg.go.dev/vuln/). We use other packages from both modules.

| Module and pinned version | Affected package | Dependabot alert numbers | Go advisory IDs |
| --- | --- | --- | --- |
| `golang.org/x/crypto` v0.37.0 | `ssh` | 1, 4–11, 13 | GO-2025-4134, GO-2026-5013 through GO-2026-5020, GO-2026-5023 |
| Same | `ssh/agent` | 2, 14–16 | GO-2025-4135, GO-2026-5005, GO-2026-5006, GO-2026-5033 |
| Same | `ssh/knownhosts` | 12 | GO-2026-5021 |
| `golang.org/x/net` v0.39.0 | `html` | 3 | GO-2026-5028 |

The proposed module upgrades require Go 1.25, which exceeds the reader's kernel support. The reason for dismissal is absence of the affected packages. [CI checks](../tools/check-dependencies.ps1) use `go list -deps -test` on Linux, the Windows maintenance tests, Linux ARM builds and the optimized service overlay. If these imports appear, review the relevant advisories again, reopen applicable alerts and verify fixes before changing the check. Keep security alerts and the weekly Go scan enabled.

## Checks and limitations

- Go module verification and ARM vet succeeded. The service uses fixed executable paths and argument arrays. The config parser rejects unknown hooks and unexpected peers. The socket limits request size and processing time for reads.
- The controller has an exported launcher and shortcut. The reviewed UI requires confirmation for a manual connection. The KOReader plugin reads IPv4 routing information and opens the controller. It does not retrieve the profile or silently start a VPN.
- The host tests cover wrong firmware and UID checks, unexpected partition state, changed maintenance files, boot changes, cancellation and failed readback. A disposable PC file exercised both write directions. Hardware power interruption and end-to-end operation of the new installer remain untested.
- Initial Go advisory screening used govulncheck built from v1.1.4 with a local [Go database](https://vuln.go.dev/). Source analysis targeted Linux ARM without cgo. Binary analysis also used symbol-bearing rebuilds with the packet overlay. The stripped service yielded 93 broad matches, including code from packages not linked into the service. Source and symbol-bearing scans both narrowed the service and probe results to [GO-2026-4971](https://pkg.go.dev/vuln/GO-2026-4971), a Windows-specific issue. It does not apply to the Linux ARM target. Neither analysis flagged a reachable advisory in the maintenance helper. These results do not cover future disclosures or establish absence of flaws.
- The public file checker verifies the exact digest of each reviewed screenshot. It also checks local Markdown links and common credential patterns in staged text. A changed image requires a fresh visual privacy review.

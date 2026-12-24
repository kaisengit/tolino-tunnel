# Changes

## v0.7.3-alpha.1 · Experimental source release

- Windows USB location and installed APK checks, protected signing passwords and verified endpoint route cleanup.
- Weekly dependency updates and Linux ARM Go advisory checks.

- Guided Windows setup for the supported stock Epos 2 firmware, with separate preflight, temporary boot, permanent install and restore steps.
- Device-specific build and backup checks. The installer uses the assigned app UID and the padded digest of the locally tested image.
- Separate Android, service, maintenance, KOReader and host test sources.

## Controller 0.7.2

- After Connect, the app checks for the first handshake up to three times while visible. Disconnect and leaving the app cancel pending checks.

## DNS recovery update

- Controller 0.7.1 distinguishes an inactive VPN awaiting DNS cleanup from an active tunnel that lost its DNS mapping.
- Service 0.4.1 detects a replacement Android network daemon and retires obsolete DNS state on disconnect.

## Component baseline

| Component | Version | Included behavior |
| --- | --- | --- |
| Android controller | 0.7 | Profile editor, local handshake time and Wi-Fi recovery |
| Service | 0.4 | Private DNS routing, smaller packet batches and memory reclamation |
| KOReader plugin | 0.6 | Route status, app shortcut and optional reading indicators |

These versions identify the starting components. A combined stable release has not been tagged.

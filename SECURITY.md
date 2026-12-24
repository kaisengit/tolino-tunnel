# Security and recovery

Tolino Tunnel runs a privileged service on a legacy reader. The project has not had an independent security audit. Use a dedicated peer with limited access to the private resources the reader needs. Revoke that peer if the reader is lost.

Read the [internal security review](docs/security-review.md) for the open release risks, evidence and recommended tests. The installer remains experimental.

## Trust boundaries

- Boot images and the host installation folder are trusted inputs. Keep them out of shared or synchronized storage. Local checksums detect mistakes. Someone who can replace both a file and its recorded digest can defeat that check.
- The service owns a private Unix socket, permits the configured Android UID and checks the app directory owner. It does not authenticate the signing certificate. Restore stock before uninstalling or replacing the controller. A changed or reused UID is unsafe to rely on.
- The app stores the profile without additional encryption in private preferences. Shared-storage imports remain readable until removed. Never commit a profile or publish logs, dumps, backups, Wi-Fi names, serials, endpoint addresses or screenshots of a real setup.
- A manually connected session can resume after Wi-Fi loss. During gaps, and on routes that take priority over the tunnel, packets can travel outside the VPN. There is no kill switch. Apps may use their own DNS.
- The Windows builder protects signing passwords with DPAPI. Software running as the same user can still sign updates. Follow the [signing backup instructions](docs/building.md).
- The temporary recovery environment permits the attached debugging host to read backup copies or request a narrowly defined write. Use one trusted PC. Leave recovery promptly. Keep USB debugging restricted to trusted hosts.

## Reporting problems

Use a private maintainer channel for sensitive security reports. Do not put an exploit, secret or full diagnostic log in a public issue. For ordinary defects include only the model, build, phase and redacted error. If a partition write was interrupted, first follow [recovery guidance](docs/recovery.md).

# License and notices

The project sources are offered under [GPL-3.0-only](LICENSE). Third-party software retains its own terms. The source checkout references the following Go modules through [go.mod](go.mod).

| Module | License text |
| --- | --- |
| golang.zx2c4.com/wireguard | [wireguard-go](notices/wireguard-go.txt) |
| golang.org/x/crypto | [crypto](notices/crypto@v0.37.0.txt) |
| golang.org/x/net | [net](notices/net@v0.39.0.txt) |
| golang.org/x/sys | [sys](notices/sys@v0.32.0.txt) |

## What GPL-3.0-only means here

You can use the project, study it and make private changes without posting them online. You may also distribute copies commercially. When distributing modified versions of the covered work, preserve notices, identify changes and license the covered work as a whole under GPLv3. Recipients must retain those freedoms. The `only` designation selects version 3 specifically.

For distributed binaries, plan how recipients will get the complete corresponding source, including the scripts needed to build and install that version. A practical download release can offer the exact source next to the binaries at no additional charge. Keep fixes, overlays, dependency sources or the applicable source arrangements and notices aligned with the release. Shipping a device with covered software can bring additional installation-information obligations.

The license does not require publishing private VPN profiles or personal backups. It grants no rights to redistribute vendor firmware. The project keeps those inputs local. The [full license](LICENSE), especially sections 2 and 4 through 6, governs distribution.

## Build inputs

The build applies a local overlay to the wireguard-go batch size and the Linux UDP coalescing guard. Upstream modules are downloaded at build time. The Go runtime is included in compiled Go programs. Review the Go distribution and dependency notices before distributing binaries.

The KOReader plugin uses the host application's interface and fonts. KOReader, SDK tools and Tolino firmware are not included. Firmware images and partition backups must remain on the user's own machine. Project and product names identify compatibility only.

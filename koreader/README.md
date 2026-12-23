# Tolino Tunnel for KOReader

Use the plugin to check routes and open the [Android controller](../docs/configuration.md). It requires the service and app on the reader. It does not create a second VPN or read WireGuard keys.

## Install

1. Exit KOReader. Copy the complete `tolinotunnel.koplugin` directory to `koreader/plugins/` on the reader.
2. Eject USB storage and start KOReader. This integration was developed with KOReader Android v2026.07.1.
3. Open **Network > Tolino Tunnel** from the gear menu. **Check WireGuard routes** reads the local routing table. **Open connection controls** opens the app. Use its normal confirmation and press Back to return.

## Optional reading indicators

Enable **Show WG in reading header** for the alternative status bar of a reflowable book in page mode. Enable **Show key in reading footer** for the status bar's external content item. Both start off. Enable the corresponding bar in KOReader. Settings changed in the file browser apply when a book opens.

![Reading footer with a key to the right of the Wi-Fi icon](../docs/images/footer.png)

The indicators update on redraw without a polling timer. They check IPv4 routes on `wlan0` and `wgtolino`, including the endpoint exception for split defaults. IPv6-only profiles and unusual split routes can give incomplete results. A visible indicator cannot establish that the peer is reachable.

To remove the integration, exit KOReader and remove only the `tolinotunnel.koplugin` directory. The Android service remains installed.

# Use Tolino Tunnel

## Import and connect

1. Create a dedicated peer on your WireGuard server. Keep the original file safe. The reader supports one interface and one peer per file.
2. Copy the `.conf` file to the reader root, `Download`, `Downloads` or `wireguard`. Eject USB storage. With storage mounted on Android, `adb -d push peer.conf /sdcard/` is another option.
3. Choose **Import .conf**, select the file and remove the shared-storage copy once the app reports success. The private copy is stored in Android preferences without additional encryption.
4. Join Wi-Fi. **Check endpoint** tests host resolution over Wi-Fi. It does not test the UDP port. Choose **Connect** and confirm. While the app is visible, it checks for the first handshake after about 1.5, 4 and 8 seconds, stopping as soon as one appears. If it still shows **No handshake yet**, send traffic to a private destination and tap **Refresh status**. Disconnect cancels the checks and shows the result as soon as cleanup finishes.

[View the connection confirmation](images/confirm.png) shown before the tunnel starts. This screenshot uses disposable example data.

## Example split tunnel

The example uses documentation addresses and placeholders. Replace them with values from your own server. Never paste a real profile into a public issue.

```ini
[Interface]
PrivateKey = <client private key>
Address = 192.0.2.2/32
DNS = 192.0.2.53
MTU = 1280

[Peer]
PublicKey = <server public key>
Endpoint = vpn.example.org:51820
AllowedIPs = 192.0.2.0/24
PersistentKeepalive = 60
```

The peer must cover each DNS server in `AllowedIPs` and the interface needs an address of the matching family. Use up to three numeric DNS addresses. Blank DNS keeps Wi-Fi DNS. The endpoint must be resolvable before the tunnel starts.

## Edit and reconnect

Disconnect first, even if the app is paused. **Edit profile** changes only the saved copy. Keys stay hidden. Import a replacement file to rotate keys. **Forget profile** removes the private copy and leaves external files alone.

| Setting | Accepted values |
| --- | --- |
| Persistent keepalive | Seconds between idle keepalives. Blank or 0 disables them. Larger values send less often. |
| MTU | 576 to 1500, default 1280 |
| Endpoint | `host:port` or `[IPv6]:port` |
| Addresses and allowed IPs | Comma-separated addresses or prefixes, up to 8 addresses and 128 routes |
| Listen port | Blank or 0 lets the system choose |
| Optional preshared key | Import with the profile |

Profiles are limited to 32,000 bytes. Shell hooks and unknown options are rejected. The service uses host masks on interface addresses and builds routes from allowed IPs.

## Sleep and status

After a manual connection the app attempts to resume on Wi-Fi return until you disconnect or reboot. Disconnect before switching networks. There is no kill switch.

**Refresh status** shows the last handshake in local time. The service rounds elapsed seconds, so the displayed time can vary by one second. A keepalive maintains a network mapping. It does not schedule a handshake at the same interval. An idle tunnel can show an old handshake. Check a private resource before diagnosing a failure.

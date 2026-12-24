# Build and test

Use Windows x64 with Windows PowerShell 5.1 and a reviewed local checkout. Run commands from the repository root. PowerShell must permit local scripts, including child processes. If your local policy allows it, `Set-ExecutionPolicy -Scope Process RemoteSigned` applies only to the current session and its children.

## Toolchain

| Tool | Configuration |
| --- | --- |
| Python | Native Windows Python 3.11 or later as `python`. Standard library only. |
| Go | Go 1.23.12 windows/amd64 as `go` for the legacy reader kernel. Use this pinned toolchain in an isolated build environment. |
| Java | JDK 8 with `JAVA_HOME` pointing at its root. Tested with 8u514. |
| Android SDK | `ANDROID_SDK_ROOT` containing `platforms\android-19\android.jar` and `build-tools\29.0.3` with aapt, dx, zipalign and apksigner. |
| USB | Android Platform Tools with `adb` and `fastboot` on PATH, plus drivers for both USB modes. |

No vendor firmware, signing material or SDK is included. The Go build downloads dependencies listed in `go.mod` and verifies them against `go.sum`. Use an empty folder outside the repository. Do not mix test output with an installation folder.

## Build without a reader

```powershell
$out = Join-Path $env:TEMP ("tolino-" + [guid]::NewGuid())
.\tools\build-app.ps1 -OutDir $out -SigningDir "$out\test-signing"
.\tools\build-service.ps1 -OutDir $out -AppUid 10123 -Tests
```

The UID above is synthetic. Never install a service built with a sample UID. The guided installer reads the assigned UID after installing the app.

The Android builder accepts `-Jdk`, `-BuildTools` and `-AndroidJar` for nonstandard layouts. Normal installations keep the signer under `%LOCALAPPDATA%\TolinoTunnel\signing`. An app update must retain the signer and UID.

### Signing key backup

Windows PowerShell protects the generated password in `password.dpapi` for the current Windows user. Back up `tunnel.jks` and the password separately. A copy of the protected file alone may become unusable after losing the Windows profile. On the original PC, use your password manager's secure import mechanism to save the decrypted value. Keep the signer outside the source tree. Never upload it to GitHub.

To restore on a new Windows account, place the original keystore in the signing folder. From that folder run the following command and enter the saved password at the hidden prompt. It will refuse to overwrite an existing protected file.

```powershell
Read-Host 'Signing password' -AsSecureString | ConvertFrom-SecureString | Out-File -Encoding ascii -NoClobber password.dpapi
```

For a legacy signer, back up the original keystore and save the password from `local.pass` in your password manager. Use the same command in a fresh signing directory containing a copy of the original keystore. Test a build there before retiring old copies. The builder refuses legacy plaintext files and incomplete key pairs.

The service builder targets Linux ARMv7 without cgo. It uses a Go build overlay for the pinned wireguard-go revision. This sets a packet batch of eight and disables receive coalescing for that small batch. A plain `go build` omits these changes. The script also produces the peerless backup probe.

## Run tests

In a fresh PowerShell session with native Go and the JDK on PATH, run the following checks.

```powershell
python -B -m unittest discover -s tests -v
go test ./tools/maintenance
go test service/config.go service/config_test.go
go test service/endpoint.go service/endpoint_test.go
go test service/resolver_state.go service/resolver_state_test.go
.\tools\test-app.ps1
```

The maintenance round trip runs when `TOLINO_FIXTURES` points to a directory with `tolino-boot.bin` and `tolino-1610-android.img`. It writes a disposable PC file. The installer runs this test before preparing the maintenance image.

## Build images offline

For maintainers with private test fixtures, place the verified OS44 archive as `tolino-1610-os44.zip`, the reader's certificate archive as `tolino-ota.zip`, and both verified stock partition copies in the build output directory. With the binaries above, the following commands reproduce the image build without communicating with a device.

```powershell
.\tools\verify-ota.ps1 -OutDir $out
python tools/build-image.py $out --probe
python tools/build-image.py $out --android
.\tools\build-maintenance.ps1 -OutDir $out -Digest (Get-Content "$out\target.sha256")
python tools/build-image.py $out --maintenance
```

Stop on any error. The probe and maintenance images are only for RAM boot. An offline build is insufficient to validate hardware or authorize a write.

## Device-only benchmarks

The optional Linux ARM test executables use synthetic in-memory TUN interfaces and ephemeral keys. Run `stock.test` and `reader.test` separately with `-test.run TestEngineMemory -test.v -test.count 3`. Run `reader.test` with `-test.run TestLoopback -test.v -test.count 3` for two-peer traffic over loopback. These tests do not require a profile. Do not substitute their RSS samples for long-running measurements on a real link.

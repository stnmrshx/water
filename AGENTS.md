# water — TUN/TAP Interface Library

## Stack
Go 1.23+ (`go.mod` declares `go 1.23.1`, toolchain `go1.24.5`). Module: `github.com/mudler/water`.

Single flat package with two sub-packages:
- **Root** — TUN/TAP device creation and I/O via cgo-free syscalls (no cgo). Platform dispatch is compile-time via build tags.
- **`waterutil/`** — packet parsing for MAC frames (TAP) and IP packets (TUN).

## Commands
```bash
make ci            # full CI: test → lint → vet → gofmt (requires sudo for tests)
make test          # builds water.test, runs with `sudo ./water.test -test.v`
make lint          # golint -set_exit_status
make vet           # go vet .
make gofmt         # gofmt -s -e -l . (prints mismatches; exit 0 regardless)
go test -c         # builds water.test binary
```

Tests that bring up real interfaces (`TestBroadcast*`, `TestUnicastTUN`) need **sudo** and the `ip` CLI. Run with `sudo go test` or `make test`.

## Architecture
- **Entry point**: `New(config Config)` in `if.go` → dispatches to platform-specific `openDev()`.
- **Deprecated APIs**: `NewTUN()` / `NewTAP()` in `if_linux.go` are being phased out; prefer `New(Config{DeviceType: TUN/TAP})`.
- **Platform files** (compile-time build tags):
  - Linux: `syscalls_linux.go`, `params_linux.go` — uses `ioctl` + `TUNSETIFF`; supports `MultiQueue`, `Persist`, `Permissions`.
  - Darwin: `syscalls_darwin.go`, `params_darwin.go` — two drivers (`MacOSDriverSystem` for TUN-only via kernel control, `MacOSDriverTunTapOSX` for both TUN/TAP via `/dev/tunX`/`/dev/tapX`). Darwin needs the 4-byte packet-info prefix stripped/reinserted by `tunReadCloser`.
  - BSD (openbsd/freebsd/netbsd): `syscalls_bsd.go`, `params_bsd.go` — opens `/dev/tunX` or `/dev/tapX` directly.
  - Windows: `syscalls_windows.go`, `params_windows.go`.
  - Others: `syscalls_other.go` returns "not implemented".
- **Darwin Go version splits**: `*_go1.11.go` and `*_legacy.go` tags gate API surface between older Go and modern versions.

## Gotchas
- Darwin **TUN only** works with `MacOSDriverSystem`; TAP requires `MacOSDriverTunTapOSX` (and `/dev/tunX`/`/dev/tapX` paths).
- Darwin reads/writes add/remove a 4-byte packet info prefix — don't slice the raw buffer before passing to `waterutil` parsers.
- On BSD, the device name must be exactly `/dev/tunX` or `/dev/tapX` (panics otherwise).
- Tests create real kernel interfaces and leave them up/down via `ip link set`. Run in environments where you can modify network state.

## Style & Conventions
- No cgo — pure Go syscalls throughout.
- Build tags use both the old `// +build` and new `go:build` syntax in some files (Darwin splits). Don't remove `// +build` lines when editing.
- Interface name length cap: 16 bytes on Linux, 15 bytes on Darwin with TunTapOSX driver.
- Generated binary: `water.test` (in `.gitignore`).

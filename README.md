# water

A simple, cgo-free Go library for creating and managing TUN/TAP network interfaces. Use it alongside the `waterutil` sub-package to parse MAC frames and IP packets from TUN/TAP devices.

**Zero cgo.** Pure Go syscalls throughout. Cross-platform: Linux, macOS, Windows, FreeBSD, OpenBSD, NetBSD.

## Quick start

```bash
# Create a TUN interface (default)
dev, err := water.New(water.Config{DeviceType: water.TUN})
if err != nil { panic(err) }
defer dev.Close()

// Read packets
buf := make([]byte, 1522)
n, err := dev.Read(buf)

// Write packets
_, err = dev.Write(buf[:n])
```

The `waterutil` sub-package provides functions to extract MAC addresses, IP fields, protocols, and payload from the raw byte slices returned by `dev.Read()` / consumed by `dev.Write()`.

## Supported platforms

| Platform | TUN | TAP | Notes |
| --- | --- | --- | --- |
| Linux | ✅ | ✅ | `ioctl` + `TUNSETIFF`; supports MultiQueue, Persist, Permissions |
| macOS | ✅ | ✅ | Two drivers: `MacOSDriverSystem` (TUN only) and `MacOSDriverTunTapOSX` (TUN+TAP via `/dev/tunX`, `/dev/tapX`) |
| Windows | ✅ | ✅ | Via wintun |
| FreeBSD, OpenBSD, NetBSD | ✅ | ✅ | Opens `/dev/tunX` / `/dev/tapX` directly; name must match format |

## API overview

```go
// New is the preferred entry point. A zero-value Config defaults to TUN.
func New(config Config) (*Interface, error)

// Deprecated: still works but prefer New()
func NewTUN(ifName string) (*Interface, error)
func NewTAP(ifName string) (*Interface, error)
```

### Platform-specific parameters (`Config.PlatformSpecificParams`)

- `Name` — interface name (empty = OS-assigned; Linux cap 16 bytes, Darwin TunTapOSX cap 15 bytes)
- `Persist` — persist the interface beyond the process lifetime (Linux)
- `Permissions` — set owner/group on the device (Linux)
- `MultiQueue` — enable multiqueue for parallel I/O (Linux, kernel ≥ 3.8)
- `Driver` — choose Darwin driver (`MacOSDriverSystem` or `MacOSDriverTunTapOSX`)

## waterutil sub-package

The `waterutil` package parses raw byte slices into MAC/IP fields:

```go
// TAP (MAC frames)
waterutil.MACDestination(buffer)   // net.HardwareAddr
waterutil.MACEthertype(buffer)     // Ethertype
waterutil.IsBroadcast(addr)        // bool
waterutil.IsIPv4Multicast(addr)    // bool

// TUN (IP packets — buffer passed as-is; don't slice before parsing on Darwin)
waterutil.IsIPv4(packet)           // bool
waterutil.IPv4Source(packet)       // net.IP
waterutil.IPv4Destination(packet)  // net.IP
waterutil.IPv4Payload(packet)      // []byte
```

See `waterutil/tap.go` and `waterutil/tun_ipv4.go` for the full list of functions.

## Building & testing

```bash
make ci       # test → lint → vet → gofmt (requires sudo)
make test     # go test -c && sudo ./water.test -test.v
make lint     # golint -set_exit_status
make vet      # go vet .
make gofmt    # gofmt -s -e -l .

# Run a single test
go test -run TestUnicastTUN -v  # needs sudo + ip CLI
```

Tests create real kernel interfaces and manipulate their state via the `ip` CLI. **Run with `sudo`** (or `make test`) to avoid permission errors.

## Architecture notes

- **No cgo.** All platform-specific logic is handled by compile-time build tags (`syscalls_linux.go`, `syscalls_darwin.go`, `syscalls_bsd.go`, `syscalls_windows.go`, `syscalls_other.go`).
- **Darwin packet-info prefix:** Darwin adds a 4-byte header to each packet. The `tunReadCloser` strips it on read and reinserts it on write — use raw buffers as-is when passing to `waterutil`.
- **BSD device names:** Must be exactly `/dev/tunX` or `/dev/tapX`; otherwise the code panics.
- **Build tags:** Some files use both old `// +build` and new `go:build` syntax (notably Darwin split files). Don't drop the `// +build` lines when editing.

## License

BSD 3-Clause. Copyright (c) 2016, StnMrshx.

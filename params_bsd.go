// +build openbsd freebsd netbsd

package water

// PlatformSpecificParams ngasih parameter di Config yang khusus buat BSD (OpenBSD, FreeBSD, NetBSD).
// Zero-value-nya valid, bakal kasih interface dengan nama dari OS.
type PlatformSpecificParams struct {
	// Name tuh nama buat interface yang mau dibuat. Ini nge-overrides
	// nama default yang dikasih OS kayak tap0 atau tun0. Kalau zero-value-nya
	// (string kosong), artinya pake default aja.
	Name string
}

func defaultPlatformSpecificParams() PlatformSpecificParams {
	return PlatformSpecificParams{
		Name: "/dev/tap0",
	}
}

package water

// MacOSDriverProvider enumerates Mac OS TUN/TAP implementations yang bisa dipake
type MacOSDriverProvider int

const (
	// MacOSDriverSystem refers ke P2P driver bawaan
	MacOSDriverSystem MacOSDriverProvider = 0
	// MacOSDriverTunTapOSX refer ke third-party tuntaposx driver
	// cek https://sourceforge.net/p/tuntaposx
	MacOSDriverTunTapOSX MacOSDriverProvider = 1
)

// PlatformSpecificParams ngasih parameter di Config yang khusus buat Mac OS.
// Zero-value-nya valid, bakal kasih interface dengan nama dari OS.
// Sekarang belum bisa set interface name di Mac OS.
type PlatformSpecificParams struct {
	// Name tuh nama yang bakal dipake di interface.
	//
	// Buat TunTapOSXDriver, formatnya kayak "tap0".
	// Buat SystemDriver, harus match `utun[0-9]+`, contoh utun233
	Name string

	// Driver harus diset kalau mau pake driver alternatif
	// misalnya TunTapOSXDriver
	Driver MacOSDriverProvider
}

func defaultPlatformSpecificParams() PlatformSpecificParams {
	return PlatformSpecificParams{}
}

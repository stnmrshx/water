package water

// DevicePermissions nentuin owner dan group owner untuk interface yang baru
// dibuat.
type DevicePermissions struct {
	// Owner tuh ID user yang bakal dikasih ownership di perangkat ini.
	// Kalau dipake ke value negatif, owner gak bakal berubah.
	// Defaultnya Linux set owner ke -1, jadi siapa aja boleh.
	Owner uint

	// Group tuh ID group yang bakal dikasih akses ke perangkat ini.
	// Kalau dipake ke value negatif, group gak bakal berubah.
	// Defaultnya Linux set group ke -1, jadi siapa aja boleh.
	Group uint
}

// PlatformSpecificParams ngasih parameter di Config yang khusus buat Linux.
// Zero-value-nya valid, bakal kasih interface dengan nama dari OS.
type PlatformSpecificParams struct {
	// Name tuh nama buat interface yang mau dibuat. Ini nge-overrides
	// nama default yang dikasih OS kayak tap0 atau tun0. Kalau zero-value-nya
	// (string kosong), artinya pake nama default aja.
	Name string

	// Persist nunjukin apakah mode persistence buat device interface
	// harus dinyalain atau dimatiin.
	Persist bool

	// Permissions, kalau gak nil, nentuin owner dan group owner untuk
	// interface ini. Kalau zero-value-nya (nil), artinya owner/group
	// gak bakal diubah.
	Permissions *DevicePermissions

	// MultiQueue nunjukin apakah flag multiqueue harus diset di
	// interface. Dari versi 3.8, Linux dukung multiqueue tuntap yang bisa
	// pake banyak file descriptor (queue) buat paralelin pengiriman
	// atau penerimaan packet.
	MultiQueue bool
}

func defaultPlatformSpecificParams() PlatformSpecificParams {
	return PlatformSpecificParams{}
}

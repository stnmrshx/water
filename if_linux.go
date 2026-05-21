package water

import (
	"fmt"
)

// NewTAP bikin interface TAP baru dengan nama ifName. Kalau ifName kosong,
// bakal dikasih nama default (tap0, tap1, ...). ifName harus max 16 byte.
// Interface TAP gak disupport di darwin.
// Nama dari ifName bisa gak diset di windows, jadi butuh ifce.Name() buat beberapa command.
//
// Deprecated: Function ini bisa aja ilang di masa depan. Pake New() aja.
func NewTAP(ifName string) (ifce *Interface, err error) {
	fmt.Println("Deprecated: NewTAP(..) may be removed in the future. Please use New() instead.")
	config := Config{DeviceType: TAP}
	config.Name = ifName
	return openDev(config)
}

// NewTUN bikin interface TUN baru dengan nama ifName. Kalau ifName kosong,
// bakal dikasih nama default (tap0, tap1, ...).
// Nama dari ifName bisa gak diset di windows, jadi butuh ifce.Name() buat beberapa command.
//
// Deprecated: Function ini bisa aja ilang di masa depan. Pake New() aja.
func NewTUN(ifName string) (ifce *Interface, err error) {
	fmt.Println("Deprecated: NewTUN(..) may be removed in the future. Please use New() instead.")
	config := Config{DeviceType: TUN}
	config.Name = ifName
	return openDev(config)
}

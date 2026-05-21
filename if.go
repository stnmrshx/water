package water

import (
	"errors"
	"io"
)

// Interface tuh interface TUN/TAP.
//
// MultiQueue (Linux kernel > 3.8): Kalau MultiQueue nyala, user harus pegang banyak
// interface buat kirim/receiver packet barengan.
// Doc kernel tentang MultiQueue: https://www.kernel.org/doc/Documentation/networking/tuntap.txt
type Interface struct {
	isTAP bool
	io.ReadWriteCloser
	name string
}

// DeviceType tuh tipe buat nelentin jenis perangkat.
type DeviceType int

// Jenis perangkat TUN dan TAP.
const (
	_ = iota
	TUN
	TAP
)

// Config ngasih parameter yang dipake buat bikin interface TUN/TAP. Dipake cuma
// pas device di-inisialisasi aja. Config zero-value juga valid kok.
type Config struct {
	// DeviceType nunjukin apakah ini TUN atau TAP.
	// Kalau zero-value, otomatis TUN.
	DeviceType DeviceType

	// PlatformSpecificParams ngasih parameter yang beda-beda tiap platform.
	// Cek komentar di tipe ini buat info lebih lanjut.
	PlatformSpecificParams
}

func defaultConfig() Config {
	return Config{
		DeviceType:             TUN,
		PlatformSpecificParams: defaultPlatformSpecificParams(),
	}
}

var zeroConfig Config

// New bikin interface TUN/TAP baru pake config.
func New(config Config) (ifce *Interface, err error) {
	if zeroConfig == config {
		config = defaultConfig()
	}
	if config.PlatformSpecificParams == zeroConfig.PlatformSpecificParams {
		config.PlatformSpecificParams = defaultPlatformSpecificParams()
	}
	switch config.DeviceType {
	case TUN, TAP:
		return openDev(config)
	default:
		return nil, errors.New("unknown device type")
	}
}

// IsTUN balikke true kalau ifce tuh interface TUN.
func (ifce *Interface) IsTUN() bool {
	return !ifce.isTAP
}

// IsTAP balikke true kalau ifce tuh interface TAP.
func (ifce *Interface) IsTAP() bool {
	return ifce.isTAP
}

// Name ngasiin nama interface dari ifce, contoh: tun0, tap1, tun0, dll.
func (ifce *Interface) Name() string {
	return ifce.name
}

package water

// PlatformSpecificParams ngasih parameter di Config yang khusus buat Windows.
// Zero-value-nya valid.
type PlatformSpecificParams struct {
	Name string
}

func defaultPlatformSpecificParams() PlatformSpecificParams {
	return PlatformSpecificParams{
		Name: "wintun",
	}
}

// +build !linux,!darwin,!windows,!freebsd,!netbsd,!openbsd

package water

// PlatformSpeficParams (note: typo as-is)
// Parameter khusus platform buat OS yang gak termasuk Linux, Darwin, Windows, BSD.
type PlatformSpecificParams struct {
}

func defaultPlatformSpecificParams() PlatformSpecificParams {
	return PlatformSpecificParams{}
}

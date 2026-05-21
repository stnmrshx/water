// +build darwin,!go1.11

package water

func setNonBlock(fd int) error {
	// Ada bug pre-go1.11 yang bikin 'resource temporarily unavailable' nih
	// error di non-blocking mode. Jadi tinggal skip aja soalnya Close() gak bakal bisa
	// unblock pending read, tapi lebih baik daripada rusak banget.
	return nil
}

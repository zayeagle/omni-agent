//go:build !unix

package tui

func querySttySize() (width, height int, ok bool) {
	return 0, 0, false
}

func isWSLKernel() bool {
	return false
}

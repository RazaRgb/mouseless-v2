//go:build windows
package mouseclick

import (
	"syscall"
	"time"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	Dpr = GetDPR()
)

const (
	MOUSEEVENTF_LEFTDOWN = 0x0002
	MOUSEEVENTF_LEFTUP   = 0x0004
)

func ClickAt(x, y int) error {

	x = int(float64(x)*Dpr*1.5)
	y = int(float64(y)*Dpr*1.5)

	procSetCursorPos.Call(uintptr(x), uintptr(y))
	procMouseEvent.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
	time.Sleep(40 * time.Millisecond)
	procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)
	return nil
}


func GetDPR() float64 {
	user32 := syscall.NewLazyDLL("user32.dll")
	procGetDpiForSystem := user32.NewProc("GetDpiForSystem")

	// GetDpiForSystem returns 96 for 100%, 120 for 125%, 144 for 150%, 192 for 200%
	dpi, _, err := procGetDpiForSystem.Call()
	if dpi == 0 || err != nil {
		return 1.0 // Fallback if call fails
	}

	return float64(dpi) / 96.0
}

//go:build windows

package mouseclick

import (
	"fmt"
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
	MOUSEEVENTF_RIGHTDOWN = 0x0008
	MOUSEEVENTF_RIGHTUP   = 0x0010
	MOUSEEVENTF_WHEEL  = 0x0800
	MOUSEEVENTF_HWHEEL = 0x1000
	WHEEL_DELTA        = 120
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

func ClickDrag(x, y int, down bool) error {

	x = int(float64(x)*Dpr*1.5)
	y = int(float64(y)*Dpr*1.5)

	procSetCursorPos.Call(uintptr(x), uintptr(y))
	time.Sleep(20 * time.Millisecond)

	if (down) {
		procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)
		time.Sleep(40 * time.Millisecond)
	} else {
		procMouseEvent.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
		time.Sleep(40 * time.Millisecond)
	}
	procSetCursorPos.Call(uintptr(x+5), uintptr(y+5))
	time.Sleep(20 * time.Millisecond)

	fmt.Println("click down", down)
	return nil
}

func RightClickAt(x, y int) error {

	x = int(float64(x) * Dpr * 1.5)
	y = int(float64(y) * Dpr * 1.5)

	procSetCursorPos.Call(uintptr(x), uintptr(y))
	procMouseEvent.Call(MOUSEEVENTF_RIGHTDOWN, 0, 0, 0, 0)
	time.Sleep(40 * time.Millisecond)
	procMouseEvent.Call(MOUSEEVENTF_RIGHTUP, 0, 0, 0, 0)
	return nil
}

func MouseMoveAt(x,y int) error {
	x = int(float64(x) * Dpr * 1.5)
	y = int(float64(y) * Dpr * 1.5)
	procSetCursorPos.Call(uintptr(x), uintptr(y))
	return nil
}

// ScrollUp moves the wheel forward (away from the user)
func ScrollUp(clicks int) error {
	procMouseEvent.Call(MOUSEEVENTF_WHEEL, 0, 0, uintptr(clicks*WHEEL_DELTA), 0)
	return nil
}

// ScrollDown moves the wheel backward (toward the user)
func ScrollDown(clicks int) error {
	// Cast to uint32 to safely pass the negative integer representation to uintptr
	scrollAmount := uint32(int32(-clicks * WHEEL_DELTA))
	procMouseEvent.Call(MOUSEEVENTF_WHEEL, 0, 0, uintptr(scrollAmount), 0)
	return nil
}

// ScrollRight moves the horizontal wheel to the right
func ScrollRight(clicks int) error {
	procMouseEvent.Call(MOUSEEVENTF_HWHEEL, 0, 0, uintptr(clicks*WHEEL_DELTA), 0)
	return nil
}

// ScrollLeft moves the horizontal wheel to the left
func ScrollLeft(clicks int) error {
	scrollAmount := uint32(int32(-clicks * WHEEL_DELTA))
	procMouseEvent.Call(MOUSEEVENTF_HWHEEL, 0, 0, uintptr(scrollAmount), 0)
	return nil
}

//func ClickUpAt(x, y int) error {
//
//	x = int(float64(x)*Dpr*1.5)
//	y = int(float64(y)*Dpr*1.5)
//
//	procSetCursorPos.Call(uintptr(x), uintptr(y))
//	procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)
//	fmt.Println("click up")
//	return nil
//}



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

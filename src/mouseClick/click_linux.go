//go:build linux

package mouseclick

import (
	"fmt"
	"os/exec"
	"os"
	"strconv"
	"strings"

)

var Dpr = GetDPR()

func ClickAt(x, y int) error {
	// Requires 'xdotool' installed on the Linux system
	x = int(float64(x)*Dpr)
	y = int(float64(y)*Dpr)
	cmd := exec.Command("xdotool", "mousemove", fmt.Sprint(x), fmt.Sprint(y), "click", "1")
	return cmd.Run()
}

func GetDPR() float64 {
	// 1. Check GDK_SCALE environment variable (used by GTK / Wails)
	if scaleStr := os.Getenv("GDK_SCALE"); scaleStr != "" {
		if val, err := strconv.ParseFloat(scaleStr, 64); err == nil && val > 0 {
			return val
		}
	}

	// 2. Query X11 Xft.dpi setting via 'xrdb'
	out, err := exec.Command("xrdb", "-query").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			if strings.HasPrefix(strings.ToLower(line), "xft.dpi:") {
				parts := strings.Split(line, ":")
				if len(parts) == 2 {
					dpiStr := strings.TrimSpace(parts[1])
					if dpi, err := strconv.ParseFloat(dpiStr, 64); err == nil && dpi > 0 {
						return dpi / 96.0
					}
				}
			}
		}
	}

	// 3. Fallback to 1.0 if scaling isn't set or detectable
	return 1.0
}

func RightClickAt(x, y int) error {
	// Requires 'xdotool' installed on the Linux system
	x = int(float64(x) * Dpr)
	y = int(float64(y) * Dpr)
	cmd := exec.Command("xdotool", "mousemove", fmt.Sprint(x), fmt.Sprint(y), "click", "3")
	return cmd.Run()
}

//TODO:
func ClickDownAt(x, y int) error {
	// Requires 'xdotool' installed on the Linux system
	x = int(float64(x)*Dpr)
	y = int(float64(y)*Dpr)
	cmd := exec.Command("xdotool", "mousemove", fmt.Sprint(x), fmt.Sprint(y), "click", "1")
	return cmd.Run()
}
func ClickUpAt(x, y int) error {
	// Requires 'xdotool' installed on the Linux system
	x = int(float64(x)*Dpr)
	y = int(float64(y)*Dpr)
	cmd := exec.Command("xdotool", "mousemove", fmt.Sprint(x), fmt.Sprint(y), "click", "1")
	return cmd.Run()
}

func MouseMoveAt(x,y int) error {
	// TODO:
	return nil
}

func ClickDrag(x, y int, down bool) error {
	// TODO:
	return nil
}

// ScrollUp moves the wheel forward (away from the user)
func ScrollUp(clicks int) error {
	cmd := exec.Command("xdotool", "click", "--repeat", fmt.Sprint(clicks), "4")
	return cmd.Run()
}

// ScrollDown moves the wheel backward (toward the user)
func ScrollDown(clicks int) error {
	cmd := exec.Command("xdotool", "click", "--repeat", fmt.Sprint(clicks), "5")
	return cmd.Run()
}

// ScrollLeft moves the horizontal wheel to the left
func ScrollLeft(clicks int) error {
	cmd := exec.Command("xdotool", "click", "--repeat", fmt.Sprint(clicks), "6")
	return cmd.Run()
}

// ScrollRight moves the horizontal wheel to the right
func ScrollRight(clicks int) error {
	cmd := exec.Command("xdotool", "click", "--repeat", fmt.Sprint(clicks), "7")
	return cmd.Run()
}

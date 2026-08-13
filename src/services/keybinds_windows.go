//go:build windows
package services

import (
	"golang.design/x/hotkey"
)

 var keyCode = struct {
	F21 int
	F22 int
	F23 int
	F24 int
}{
	F21: 0x84,
	F22: 0x85,
	F23: 0x86,
	F24: 0x87,
}

func getMainMods() []hotkey.Modifier{
	//return []hotkey.Modifier{hotkey.ModAlt, hotkey.ModShift}
	//return []hotkey.Modifier{hotkey.ModShift}
	return []hotkey.Modifier{}

}

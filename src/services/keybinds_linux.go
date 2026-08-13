//go:build linux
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
		F21: 0xFFD2,
		F22: 0xFFD3,
		F23: 0xFFD4,
		F24: 0xFFD5,
	}

func getMainMods() []hotkey.Modifier{
	//return []hotkey.Modifier{hotkey.Mod1, hotkey.ModShift}
	//return []hotkey.Modifier{hotkey.ModShift}
	return []hotkey.Modifier{}

}

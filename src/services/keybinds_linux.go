//go:build linux
package services

import (
	"golang.design/x/hotkey"
)


func getMainMods() []hotkey.Modifier{
	//return []hotkey.Modifier{hotkey.Mod1, hotkey.ModShift}
	//return []hotkey.Modifier{hotkey.ModShift}
	return []hotkey.Modifier{}

}

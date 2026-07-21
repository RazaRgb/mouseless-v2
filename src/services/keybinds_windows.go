//go:build windows
package services

import (
	"golang.design/x/hotkey"
)


func getMainMods() []hotkey.Modifier{
	//return []hotkey.Modifier{hotkey.ModAlt, hotkey.ModShift}
	//return []hotkey.Modifier{hotkey.ModShift}
	return []hotkey.Modifier{}

}

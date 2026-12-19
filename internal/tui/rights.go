package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// RightsText is id, or with windows the text beside it that names the rights of an administrator in place of sudo. The
// catalog then holds it under id with WindowsEnding.
func RightsText(windows bool, id kit.TextID) kit.TextID {
	if windows {
		return id + WindowsEnding
	}
	return id
}

// WindowsEnding marks the texts for Windows, see RightsText.
const WindowsEnding = ".windows"

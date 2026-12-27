package main

import (
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// Bubble Tea asks the terminal to tell apart keys that used to look the same, such as shift+enter
// and enter, or ctrl+m and enter. Not every terminal can, and the screens don't need it, so here
// each is again the key it always was.
func plainKey(k tea.KeyPressMsg) tea.KeyPressMsg {
	k.Mod &^= tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	if k.Mod.Contains(tea.ModCtrl) && k.Code < unicode.MaxASCII && unicode.IsLetter(k.Code) {
		k.Code = unicode.ToLower(k.Code)
		k.Mod &^= tea.ModShift
	}
	if k.Mod == tea.ModCtrl {
		switch k.Code {
		case 'm':
			return tea.KeyPressMsg{Code: tea.KeyEnter}
		case 'i':
			return tea.KeyPressMsg{Code: tea.KeyTab}
		case '[':
			return tea.KeyPressMsg{Code: tea.KeyEscape}
		}
	}
	if k.Code == tea.KeyKpEnter {
		k.Code = tea.KeyEnter
	}
	switch k.Code {
	case tea.KeyEnter, tea.KeyEscape, tea.KeyBackspace:
		k.Mod &^= tea.ModShift | tea.ModCtrl
	case tea.KeyTab:
		k.Mod &^= tea.ModCtrl
	case tea.KeySpace:
		k.Mod &^= tea.ModShift
	}
	return k
}

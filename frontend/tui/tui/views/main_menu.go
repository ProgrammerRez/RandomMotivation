package views

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Selection is a simple radio-style menu (used for the Login/Sign Up/Exit
// main menu).
type Selection struct {
	options []string
	cursor  int
}

func NewSelection(options []string) Selection {
	return Selection{
		options: options,
		cursor:  0,
	}
}

// Update takes a value receiver and returns a new Selection rather than
// mutating in place - the caller (models.go) reassigns the result back
// onto m.mainMenu itself: `m.mainMenu, _, _ = m.mainMenu.Update(msg)`.
// That's the same "return the new state, don't mutate the old one"
// pattern Bubble Tea uses everywhere, so it's kept as-is here.
func (s Selection) Update(msg tea.Msg) (Selection, int, bool) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.options)-1 {
				s.cursor++
			}
		case "enter":
			return s, s.cursor, true
		}
	}
	return s, s.cursor, false
}

func (s Selection) View() string {
	var out string

	for i, option := range s.options {
		radio := "◯"
		if i == s.cursor {
			radio = "◉"
			out += fmt.Sprintf("%s %s\n", radio, lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(option))
		} else {
			out += fmt.Sprintf("%s %s\n", radio, option)
		}
	}
	return out
}
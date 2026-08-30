package views

import (
	"tui/client"
	"tui/schema"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	// v2 build - see the comment in chat.go for why the v1 bubbles
	// package never showed typed characters under a v2 tea.Program.
	"charm.land/bubbles/v2/textinput"
)

// SignUpModel is the state for the sign-up screen.
type SignUpModel struct {
	Inputs     []textinput.Model
	Err        error
	FocusIndex int
	Loading    bool
}

// NewSignUp builds the sign-up form. Only the first field (Username)
// starts focused - previously both Username and Email had .Focus()
// called on them, which left two inputs simultaneously "active" and
// made FocusIndex (which starts at 0, i.e. Username) out of sync with
// which field actually behaved as focused.
func NewSignUp() SignUpModel {
	username := textinput.New()
	username.Placeholder = "Username"
	username.Focus()

	email := textinput.New()
	email.Placeholder = "Email"

	password := textinput.New()
	password.Placeholder = "Password"
	password.EchoMode = textinput.EchoPassword

	return SignUpModel{
		Inputs:     []textinput.Model{username, email, password},
		FocusIndex: 0,
	}
}

// UpdateFocus focuses whichever input matches FocusIndex and blurs the
// rest, the same way LoginModel.UpdateFocus does.
func (s *SignUpModel) UpdateFocus() {
	for i := 0; i < len(s.Inputs); i++ {
		if i == s.FocusIndex {
			s.Inputs[i].Focus()
		} else {
			s.Inputs[i].Blur()
		}
	}
}

// SendSignUpPayload runs the sign-up request and returns the resulting
// tea.Msg (success or error).
//
// On failure this used to call log.Fatalf, which kills the entire
// program - so any rejected sign-up (duplicate email, weak password,
// server hiccup, anything) would crash the whole TUI instead of just
// showing an error on screen. That's removed: errors are now reported
// the same way login errors are, through errorsMsg(err), letting
// models.go show them in the form and let the user try again.
func (m SignUpModel) SendSignUpPayload(connection client.Connection, successMsg func() tea.Msg, errorsMsg func(error) tea.Msg) tea.Msg {
	var signUpResp bool

	signUpData := &schema.SignUp{
		Username:     m.Inputs[0].Value(),
		Email:        m.Inputs[1].Value(),
		PasswordHash: m.Inputs[2].Value(),
	}

	err := connection.HandleQuery("/signup", signUpData, &signUpResp, false, true)
	if err != nil {
		return errorsMsg(err)
	}
	return successMsg()
}

// View renders the sign-up form.
func (s *SignUpModel) View(boxStyle lipgloss.Style) string {
	var str string

	for i, input := range s.Inputs {
		str += input.View() + "\n"
		// Only add the extra blank line *between* inputs, not after the
		// last one - matches the spacing used on the login form.
		if i < len(s.Inputs)-1 {
			str += "\n"
		}
	}

	btn := "[Submit]"
	if s.FocusIndex == len(s.Inputs) {
		btn = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true).Render("> [Submit] <")
	}

	str += "\n" + btn + "\n"

	if s.Loading {
		str += "Authenticating"
	}

	if s.Err != nil {
		str += "\n Error: " + s.Err.Error()
	}

	// No .Copy() needed - boxStyle already arrived here as an independent
	// value (see the note in chat.go).
	return boxStyle.Render(str)
}
package views

import (
	"tui/client"
	"tui/schema"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	// v2 build - see the comment in chat.go for why the v1
	// github.com/charmbracelet/bubbles/textinput package silently ate
	// every keystroke under a v2 tea.Program.
	"charm.land/bubbles/v2/textinput"
)

// LoginModel is the state for the login screen.
type LoginModel struct {
	Inputs     []textinput.Model
	Err        error
	FocusIndex int
	Loading    bool
}

// NewLoginModel builds the login form with the email field focused first.
func NewLoginModel() LoginModel {
	email := textinput.New()
	email.Placeholder = "Email"
	email.Focus()

	password := textinput.New()
	password.Placeholder = "Password"
	password.EchoMode = textinput.EchoPassword
	password.EchoCharacter = '*'

	return LoginModel{
		Inputs:     []textinput.Model{email, password},
		FocusIndex: 0,
	}
}

// UpdateFocus focuses whichever input matches FocusIndex and blurs the
// rest. Inputs[i].Focus()/Blur() use pointer receivers, and indexing a
// slice like this is addressable, so this mutates the actual elements
// already stored in l.Inputs - there's no separate copy floating around
// to fall out of sync with what's rendered.
func (l *LoginModel) UpdateFocus() tea.Cmd {
	for i := 0; i < len(l.Inputs); i++ {
		if i == l.FocusIndex {
			l.Inputs[i].Focus()
		} else {
			l.Inputs[i].Blur()
		}
	}
	return nil
}

// SendLoginPayload runs the login request and returns the resulting
// tea.Msg directly (success or error) rather than a tea.Cmd.
//
// That distinction matters: the caller in models.go wraps this call in
// exactly one `func() tea.Msg { ... }`, which is what makes it a valid
// tea.Cmd. Previously this function returned a tea.Cmd itself, and the
// caller wrapped it *again* - so the "Msg" that came back out was
// actually a func value, which never matched the LoginSuccessMsg /
// LoginErrMsg cases in Update. That's why submitting the login form
// looked like it did nothing.
func (l *LoginModel) SendLoginPayload(conn client.Connection, successMsg func(string) tea.Msg, errorMsg func(error) tea.Msg) tea.Msg {
	email := l.Inputs[0].Value()
	password := l.Inputs[1].Value()

	var loginResp schema.LoginResponse
	loginData := &schema.Login{
		Email:        email,
		PasswordHash: password,
	}

	// &loginResp - a pointer - is required so HandleQuery can actually
	// write the decoded response into it. Passing loginResp by value (as
	// this used to) meant the request still went out over the network,
	// but any JSON returned was unmarshaled into a throwaway copy, so
	// loginResp.AccessToken was always empty back here.
	err := conn.HandleQuery("/login", loginData, &loginResp, false, true)
	if err != nil {
		return errorMsg(err)
	}

	// Session is applied once, back in models.go's LoginSuccessMsg
	// handler - not here. This function's job is just to talk to the API
	// and report what happened; it doesn't reach into shared state like
	// conn's session itself.
	return successMsg(loginResp.AccessToken)
}

// View renders the login form.
func (l *LoginModel) View(boxStyle lipgloss.Style) string {
	var s string

	s += "Login Form \n\n"

	for i, input := range l.Inputs {
		s += input.View() + "\n"

		if i < len(l.Inputs)-1 {
			s += "\n"
		}
	}

	btn := "[Submit]"
	if l.FocusIndex == len(l.Inputs) {
		btn = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true).Render("> [Submit] <")
	}
	s += "\n" + btn + "\n"

	if l.Loading {
		s += "Authenticating"
	}

	if l.Err != nil {
		s += "\nError: " + l.Err.Error()
	}

	// boxStyle was already passed by value; no .Copy() needed before
	// Render (see the note in chat.go for why).
	return boxStyle.Render(s)
}
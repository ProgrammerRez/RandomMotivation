package views

import (
	"tui/client"
	"tui/schema"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/bubbles/textinput"
)


//  The main model
type LoginModel struct{
	Inputs 		[]textinput.Model
	Err 		error
	FocusIndex 	int
	Loading 	bool
}

// Creates a New Login Model
func NewLoginModel() LoginModel{

	email := textinput.New()
	email.Placeholder = "Email"
	email.Focus()

	password := textinput.New()
	password.Placeholder = "Password"
	password.EchoMode = textinput.EchoPassword
	password.EchoCharacter = '*'

	return LoginModel{
		Inputs: []textinput.Model{email, password},
		FocusIndex: 0,
	}
}


// Updates Focus Between Different Input Fields
func (l *LoginModel) UpdateFocus() tea.Cmd{

	for i:=0; i<len(l.Inputs); i++{
		if i == l.FocusIndex{
			l.Inputs[i].Focus()
		}else{
			l.Inputs[i].Blur()
		}
	}
	return nil
}

// The API Query Logic
func (l *LoginModel) SendLoginPayload(conn client.Connection, successMsg func(string) tea.Msg, errorsMsg func(error) tea.Msg) tea.Cmd{
	return func() tea.Msg {
		
		email := l.Inputs[0].Value()
		password := l.Inputs[1].Value()
		
		var loginResp schema.LoginResponse

		loginData := &schema.Login{
		Email: email,
		PasswordHash: password,
		}
		err := conn.HandleQuery("/login", loginData, loginResp, false, true)

		if err != nil{
			return errorsMsg
		}

		conn.SetSession(loginResp.AccessToken)
		return successMsg(loginResp.AccessToken)
		}
}


// Rendering the View
func (l *LoginModel) View(boxStyle lipgloss.Style) string{

	var s string

	s += "Login Form \n\n"

	for i, input := range(l.Inputs){
		s+=input.View() + "\n"

		if i < len(l.Inputs) - 1{
			s+="\n"
		}
	}

	btn  := "[Submit]"

	if l.FocusIndex == len(l.Inputs){
		btn = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true).Render("> [Submit] <")
	}
	s += "\n" + btn + "\n"

	if l.Loading{
		s += "Authenticating"
	}

	if l.Err != nil {
		s += "\nError: " + l.Err.Error()
	}

	return boxStyle.Copy().Render(s)
}
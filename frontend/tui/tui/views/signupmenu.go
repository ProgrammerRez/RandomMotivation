package views

import (
	"log"
	"tui/client"
	"tui/schema"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/bubbles/textinput"
)



type SignUpModel struct{
	Inputs 		[]textinput.Model
	Err 		error
	FocusIndex 	int
	Loading 	bool
}


// New Model Generation
func NewSignUp() SignUpModel{

	username := textinput.New()
	username.Placeholder = "Username"
	username.Focus()

	email := textinput.New()
	email.Placeholder = "Email"
	email.Focus()

	password := textinput.New()
	password.Placeholder = "Password"

	password.EchoMode = textinput.EchoPassword

	return SignUpModel{
		Inputs: 	[]textinput.Model{username, email, password},
		FocusIndex: 0,
	}
	
}

// Update Focus on Field Change
func (s *SignUpModel) UpdateFocus(){
	// cmds := make([]tea.Cmd, len(s.Inputs))

	for i:=0; i < len(s.Inputs); i++{
		if i == s.FocusIndex{
			s.Inputs[i].Focus()
		}else{
			s.Inputs[i].Blur()
		}
	}
}


// Sign Up Payload Request
func (m SignUpModel) SendSignUpPayload(connection client.Connection, successMsg func() tea.Msg, errorsMsg func(error) tea.Msg) tea.Msg{

	var signUpResp bool

	signUpData := &schema.SignUp{
		Username: 		m.Inputs[0].Value(),
		Email: 			m.Inputs[1].Value(),
		PasswordHash:	m.Inputs[2].Value(),
	}

	err := connection.HandleQuery("/signup", signUpData, &signUpResp, false, true)

	if err != nil{
		log.Fatalf("Sign Up error %v", err)
		return errorsMsg(err)
	}
	return successMsg()
}

// Render Page View

func (s *SignUpModel) View(boxStyle lipgloss.Style) string{

	var str string

	for i, input := range(s.Inputs){
		str += input.View() + "\n"
		if i < len(s.Inputs){
			str += "\n"
		}
	}

	btn := "[Submit]"

	if s.FocusIndex == len(s.Inputs){
		btn = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true).Render("> [Submit] <")
	}

	str += "\n" + btn + "\n"

	if s.Loading{
		str += "Authenticating"
	}

	if s.Err != nil{
		str += "\n Error: " + s.Err.Error()
	}

	return boxStyle.Copy().Render(str)
}

package main

import (
	"tui/client"
	"tui/tui/views"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)

type MainModel struct {
	state      ViewState
	conn       client.Connection
	mainMenu   views.Selection
	loginForm  views.LoginModel
	signUpForm views.SignUpModel
	chat       views.ChatModel
}

func NewMainModel(conn client.Connection) MainModel {
	return MainModel{
		state:      MainMenu,
		conn:       conn,
		mainMenu:   views.NewSelection([]string{"Login", "Sign Up", "Exit"}),
		loginForm:  views.NewLoginModel(),
		signUpForm: views.NewSignUp(),
		chat:       views.NewChatModel(),
	}
}

func (m *MainModel) Init() tea.Cmd {
	return nil
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok && keyMsg.String() == "ctrl+c" {
		return &m, tea.Quit
	}

	switch m.state {

	case MainMenu:
		var selectedIdx int
		var chosen bool

		m.mainMenu, selectedIdx, chosen = m.mainMenu.Update(msg)

		if chosen {
			switch selectedIdx {
			case 0:
				m.state = LoginPage
			case 1:
				m.state = SignUpPage
			case 2:
				return &m, tea.Quit
			}
		}

	case LoginPage:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = MainMenu
				return &m, nil
			case "tab", "down":
				m.loginForm.FocusIndex = (m.loginForm.FocusIndex + 1) % (len(m.loginForm.Inputs) + 1)
				m.loginForm.UpdateFocus()
				return &m, nil
			case "enter":
				if m.loginForm.FocusIndex == len(m.loginForm.Inputs) {
					m.loginForm.Loading = true
					return &m, m.loginForm.SendLoginPayload(
						m.conn,
						func(token string) tea.Msg { return LoginSuccessMsg{}},
						func(err error) tea.Msg { return LoginErrMsg{err: err} },
					)
				}
			}

		case LoginSuccessMsg:
			m.loginForm.Loading = false
			m.conn.SetSession("")
			m.state = ChatPage
			return &m, nil

		case LoginErrMsg:
			m.loginForm.Loading = false
			m.loginForm.Err = msg.err
			return &m, nil
		}

		if m.loginForm.FocusIndex < len(m.loginForm.Inputs) {
			m.loginForm.Inputs[m.loginForm.FocusIndex], _ = m.loginForm.Inputs[m.loginForm.FocusIndex].Update(msg)
			return &m, nil
		}

	case SignUpPage:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = MainMenu
				return &m, nil
			case "tab", "down":
				m.signUpForm.FocusIndex = (m.signUpForm.FocusIndex + 1) % (len(m.signUpForm.Inputs) + 1)
				m.signUpForm.UpdateFocus()
				return &m, nil
			case "enter":
				if m.signUpForm.FocusIndex == len(m.signUpForm.Inputs) {
					m.signUpForm.Loading = true
					return &m,func() tea.Msg {
						return m.signUpForm.SendSignUpPayload(
						m.conn,
						func() tea.Msg {return SignUpSuccessMsg{} },
						func(err error) tea.Msg { return SignUpErrMsg{err: err} },
					)
				}
				}
			}

		case SignUpSuccessMsg:
			m.signUpForm.Loading = false
			m.state = MainMenu
			return &m, nil

		case SignUpErrMsg:
			m.signUpForm.Loading = false
			m.signUpForm.Err = msg.err
			return &m, nil
		}

		if m.signUpForm.FocusIndex < len(m.signUpForm.Inputs) {
			m.signUpForm.Inputs[m.signUpForm.FocusIndex], _ = m.signUpForm.Inputs[m.signUpForm.FocusIndex].Update(msg)
			return &m, nil
		}

	case ChatPage:
		var cmd tea.Cmd
		m.chat.Textarea, cmd = m.chat.Textarea.Update(msg)
		return &m, cmd
	}

	return &m, nil
}

func (m *MainModel) View() tea.View {
	var body string

	switch m.state {
	case MainMenu:
		body = boxStyle.Render(m.mainMenu.View())
	case LoginPage:
		body = m.loginForm.View(boxStyle)
	case SignUpPage:
		body = m.signUpForm.View(boxStyle)
	case ChatPage:
		body = m.chat.View(boxStyle)
	}

	v := tea.NewView(body)
	v.AltScreen = true
	return v
}
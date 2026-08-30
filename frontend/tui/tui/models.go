package main

import (
	"tui/client"
	"tui/tui/views"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// boxStyle is a single shared, read-only lipgloss.Style. Because
// lipgloss.Style is a value type (not a pointer), passing it around and
// calling .Render(...) on it can never mutate this original - every
// Render() call returns a brand new string and leaves boxStyle untouched.
// That's why the views below no longer call the old boxStyle.Copy():
// in Lip Gloss v2 Copy() is deprecated and is a no-op ("to copy just use
// assignment"), so it was doing nothing except adding noise.
var boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)

type MainModel struct {
	state      ViewState
	conn       client.Connection
	mainMenu   views.Selection
	loginForm  views.LoginModel
	signUpForm views.SignUpModel
	chat       views.ChatModel
}

func NewMainModel(conn client.Connection) *MainModel {
	return &MainModel{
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

func (m *MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok && keyMsg.String() == "ctrl+c" {
		return m, tea.Quit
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
				m.loginForm.FocusIndex = 0
				m.loginForm.UpdateFocus()
			case 1:
				m.state = SignUpPage
				m.signUpForm.FocusIndex = 0
				m.signUpForm.UpdateFocus()
			case 2:
				return m, tea.Quit
			}
		}

	case LoginPage:
		// Only navigation/submit keys are special-cased here. Any other
		// key (letters, backspace, etc.) falls straight through this
		// switch with no case matching, then hits the "forward everything
		// else to the focused input" block right below the switch. That
		// fallthrough is intentional and is how typing actually reaches
		// the textinput - see the comment on that block for the bug that
		// used to break it.
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = MainMenu
				return m, nil
			case "tab", "down":
				m.loginForm.FocusIndex = (m.loginForm.FocusIndex + 1) % (len(m.loginForm.Inputs) + 1)
				m.loginForm.UpdateFocus()
			case "up":
				if m.loginForm.FocusIndex > 0 {
					m.loginForm.FocusIndex--
				} else {
					m.loginForm.FocusIndex = len(m.loginForm.Inputs)
				}
				m.loginForm.UpdateFocus()
			case "enter":
				if m.loginForm.FocusIndex == len(m.loginForm.Inputs) {
					m.loginForm.Loading = true

					// SendLoginPayload now returns a tea.Msg directly
					// (see login.go), so this one func() tea.Msg wrapper
					// is the only wrapping that happens - that's what
					// makes it a valid tea.Cmd. It used to wrap a
					// function that itself returned a tea.Cmd, which
					// produced a func value disguised as a Msg that
					// never matched LoginSuccessMsg/LoginErrMsg below,
					// so submitting the form silently did nothing.
					return m, func() tea.Msg {
						return m.loginForm.SendLoginPayload(
							m.conn,
							func(token string) tea.Msg { return LoginSuccessMsg{Token: token} },
							func(err error) tea.Msg { return LoginErrMsg{err: err} },
						)
					}
				}
			}

		case LoginSuccessMsg:
			m.loginForm.Loading = false
			// The session token is applied here, once, and nowhere else.
			// login.go used to also call conn.SetSession internally,
			// which meant every successful login set the same token
			// twice for no benefit - harmless but wasteful, and a
			// second place someone could forget to update if the field
			// on Connection ever changed.
			m.conn.SetSession(msg.Token)
			m.state = ChatPage
			return m, nil

		case LoginErrMsg:
			m.loginForm.Loading = false
			m.loginForm.Err = msg.err
			return m, nil
		}

		// Anything that wasn't esc/tab/down/up/enter (i.e. normal
		// typing) gets forwarded to whichever input currently has
		// focus, which is what actually renders each keystroke.
		if m.loginForm.FocusIndex < len(m.loginForm.Inputs) {
			m.loginForm.Inputs[m.loginForm.FocusIndex], _ = m.loginForm.Inputs[m.loginForm.FocusIndex].Update(msg)
			return m, nil
		}

	case SignUpPage:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = MainMenu
				return m, nil
			case "tab", "down":
				m.signUpForm.FocusIndex = (m.signUpForm.FocusIndex + 1) % (len(m.signUpForm.Inputs) + 1)
				m.signUpForm.UpdateFocus()
			case "up":
				if m.signUpForm.FocusIndex > 0 {
					m.signUpForm.FocusIndex--
				} else {
					m.signUpForm.FocusIndex = len(m.signUpForm.Inputs)
				}
				m.signUpForm.UpdateFocus()
			case "enter":
				if m.signUpForm.FocusIndex == len(m.signUpForm.Inputs) {
					m.signUpForm.Loading = true

					// SendSignUpPayload already returns tea.Msg, so
					// wrapping it once here is correct as-is.
					return m, func() tea.Msg {
						return m.signUpForm.SendSignUpPayload(
							m.conn,
							func() tea.Msg { return SignUpSuccessMsg{} },
							func(err error) tea.Msg { return SignUpErrMsg{err: err} },
						)
					}
				}
			}

		case SignUpSuccessMsg:
			m.signUpForm.Loading = false
			m.state = MainMenu
			return m, nil

		case SignUpErrMsg:
			m.signUpForm.Loading = false
			m.signUpForm.Err = msg.err
			return m, nil
		}

		if m.signUpForm.FocusIndex < len(m.signUpForm.Inputs) {
			m.signUpForm.Inputs[m.signUpForm.FocusIndex], _ = m.signUpForm.Inputs[m.signUpForm.FocusIndex].Update(msg)
			return m, nil
		}

	case ChatPage:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "esc":
				m.state = MainMenu
				return m, nil
			case "enter":
				userPrompt := m.chat.Textarea.Value()
				if userPrompt == "" {
					return m, nil
				}

				// append() here only ever grows m.chat.Messages, which
				// no other part of the app holds a reference to, so
				// there's no risk of it silently overwriting a slice
				// someone else is still reading.
				m.chat.SetMessages(append(m.chat.Messages, "You: "+userPrompt))
				m.chat.Textarea.Reset()

				return m, func() tea.Msg {
					var botResponse string
					err := m.conn.HandleQuery("/local_chat", userPrompt, &botResponse, true, true)
					if err != nil {
						return views.ChatErrMsg{Err: err}
					}
					return views.ChatResponseMsg(botResponse)
				}
			}

		case views.ChatResponseMsg:
			m.chat.SetMessages(append(m.chat.Messages, "AI: "+string(msg)))
			return m, nil

		case views.ChatErrMsg:
			m.chat.SetMessages(append(m.chat.Messages, "Error: "+msg.Err.Error()))
			return m, nil
		}

		m.chat.Textarea, _ = m.chat.Textarea.Update(msg)
		m.chat.Viewport, _ = m.chat.Viewport.Update(msg)
		return m, nil
	}

	return m, nil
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
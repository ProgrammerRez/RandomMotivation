package main

// ViewState represents which screen of the TUI is currently active. The
// MainModel switches both its Update logic and its View rendering on this
// value, so any new screen needs a new constant here as well as a new
// case in models.go's Update/View switches.
type ViewState int

const (
	MainMenu ViewState = iota
	SignUpPage
	LoginPage
	ChatPage
)

// LoginSuccessMsg / LoginErrMsg are the two outcomes SendLoginPayload
// (login.go) can produce. They carry data only - no logic - so that the
// one place that reacts to them (models.go's LoginPage case) is the only
// place that mutates state like m.conn or m.state. Keeping side effects
// in a single spot is what lets us safely fire off these payloads as
// plain background commands.
type LoginSuccessMsg struct {
	Token string
}
type LoginErrMsg struct{ err error }

// SignUpSuccessMsg / SignUpErrMsg mirror the login messages above for the
// sign-up flow.
type SignUpSuccessMsg struct{}
type SignUpErrMsg struct{ err error }

// NOTE: this file used to also declare ChatResponsMsg/ChatErrMsg (note the
// typo - "Respons", missing the "e"). Those were dead code: chat.go
// already defines the correctly spelled views.ChatResponseMsg and
// views.ChatErrMsg, and models.go uses those. The duplicate, misspelled
// versions here were never referenced by anything and only made it easy
// to accidentally wire a handler to the wrong type, so they've been
// removed.
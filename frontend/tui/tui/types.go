package main

type ViewState int

// For Navigation
const (
	MainMenu ViewState = iota
	SignUpPage
	LoginPage
	ChatPage
)

// Custom Messages for Sucess and Failiure
type LoginSuccessMsg struct{}
type LoginErrMsg struct{err error}

type SignUpSuccessMsg struct{}
type SignUpErrMsg struct{err error}

type ChatSuccessMsg struct{}
type ChatErrMsg struct{err error}
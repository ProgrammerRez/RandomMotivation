package tui

import (
	"errors"
	"fmt"
	"log"
	"tui/client"
	"tui/schema"

	"github.com/rivo/tview"
)

func SignUpPage(pages *tview.Pages, connection client.Connection) tview.Primitive{

	var username, email, password string

	form := tview.NewForm().
	AddInputField("Username", "", 20, nil, func(text string) {username=text}).
	AddInputField("Email", "", 20, nil, func(text string) {email=text}).
	AddPasswordField("Password", "", 20, '*', func(text string) {password=text}).

	// TODO: Attach it to the request code
	AddButton("Submit", func(){
				err := SendSignUpPayload(connection, username, email, password)
				
				if err != nil{
					log.Fatalf("Login Error %v", err)
				}
				
				fmt.Println(err)
				pages.SwitchToPage("main_menu")
	}).
	AddButton("Submit", func(){
				pages.SwitchToPage("main_menu")
	})

	form.SetBorder(true).SetTitle(" Sign Up ")
	return form
}


func SendSignUpPayload(connection client.Connection, username, email, password string) error{

	var signUpResp bool

	signUpData := &schema.SignUp{
		Username: username,
		Email: email,
		PasswordHash: password,
	}

	err := connection.HandleQuery("/signup", signUpData, &signUpResp, false, true)

	if err != nil{
		log.Fatalf("Sign Up error %v", err)
		return errors.New("Sign Up error")
	}
	return nil
}
package tui

import (
	"fmt"
	"log"
	client "tui/client"
	schema "tui/schema"

	"github.com/rivo/tview"
)

func LoginPage(pages *tview.Pages, connection client.Connection) tview.Primitive{

	var email, password string

	form := tview.NewForm().
	AddInputField("Email", "", 20, nil, func(text string) {email = text}).
	AddPasswordField("Password", "", 20, '*', func(text string) {password = text}).
	
	AddButton("Submit", func(){
		err := SendLoginPayload(connection, email, password)
		if err != nil{
			log.Fatalf("Login Error %v", err)
		fmt.Println(err)
		pages.SwitchToPage("main_menu")
	}
	}).
	AddButton("Back", func() {
		pages.SwitchToPage("main_menu")
	})
	form.SetBorder(true).SetTitle(" Login ")
	return form
}

func SendLoginPayload(connection client.Connection ,email , password string) any{
	
	var loginResp schema.LoginResponse

	loginData := &schema.Login{
		Email: email,
		PasswordHash: password,
	}
	connection.HandleQuery("/login", loginData, loginResp, false, true)
	return loginResp
}
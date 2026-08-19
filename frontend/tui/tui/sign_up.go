package main

import "github.com/rivo/tview"

func SignUpPage(pages *tview.Pages) tview.Primitive{
	form := tview.NewForm().
	AddInputField("Username", "", 20, nil, nil).
	AddInputField("Email", "", 20, nil, nil).
	AddPasswordField("Password", "", 20, '*', nil).

	// TODO: Attach it to the request code
	AddButton("Submit", func(){
				pages.SwitchToPage("main_menu")
	}).
	AddButton("Submit", func(){
				pages.SwitchToPage("main_menu")
	})

	form.SetBorder(true).SetTitle(" Sign Up ")
	return form
}
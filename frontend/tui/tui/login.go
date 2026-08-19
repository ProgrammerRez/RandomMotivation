package main

import "github.com/rivo/tview"

func LoginPage(pages *tview.Pages) tview.Primitive{
	form := tview.NewForm().
	AddInputField("Email", "", 20, nil, nil).
	AddPasswordField("Password", "", 20, '*', nil).
	// TODO: Add the Submit Details Func for submitting to API
	AddButton("Submit", func(){
		pages.SwitchToPage("main_menu")
	}).
	AddButton("Back", func() {
		pages.SwitchToPage("main_menu")
	})
	form.SetBorder(true).SetTitle(" Login ")
	return form
}
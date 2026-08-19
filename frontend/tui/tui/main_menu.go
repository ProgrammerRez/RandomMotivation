package main

import "github.com/rivo/tview"

func main(){
	app := tview.NewApplication()
	pages := tview.NewPages()

	// Main Menu Page

	menu := InitSelectionList(
				[]string{"Sign Up", "Login"},
				func(index int, option string) {
					switch option{
					case "Sign Up":
						pages.SwitchToPage("signup_page")
					
					case "Login":
						pages.SwitchToPage("login_page")
					}
				})
				menu.SetBorder(true).SetTitle(" Main Menu ")	

				pages.AddPage("main_menu", menu, true, true)
				pages.AddPage("signup_page", SignUpPage(pages), true, false)
				pages.AddPage("login_page", LoginPage(pages), true, false)

				if err := app.SetRoot(pages, true).Run(); err != nil{
					panic(err)
				}
}
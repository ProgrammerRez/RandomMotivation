package main

import (
	"time"
	// "tui/schema"
	// "net/http"
	tr "tui/tui"
	clt "tui/client"

	"github.com/rivo/tview"
)



func main(){
	conn := clt.NewConnection(120*time.Second)
	// data := &schema.Login{
	// 	// Username: "Rez",
	// 	Email: "1235@gmail.com",
	// 	PasswordHash: "123",
	// }
	
	// var healthresp schema.LoginResponse

	// // Pass pointer &healthresp so Unmarshal can populate it
	// err := conn.HandleQuery("/login", "", data, &healthresp, false, true)
	// if err != nil {
	// 	log.Fatalf("Login error: %v", err)
	// }

	// // Access AccessToken directly on healthresp
	// fmt.Printf("Access Token: %s\n", healthresp.AccessToken)


	// var queryresp schema.APIResponse
	// new_data := &schema.APIQuery{
	// 	Query: "Hello",
	// }
	// err = conn.HandleQuery("/online_chat", healthresp.AccessToken, new_data, &queryresp, true, true)
	// if err != nil {
	// 	log.Fatalf("Chat error: %v", err)
	// }


	app := tview.NewApplication()
	pages := tview.NewPages()

	// Main Menu Page

	menu := tr.InitSelectionList(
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
				pages.AddPage("signup_page", tr.SignUpPage(pages, conn), true, false)
				pages.AddPage("login_page", tr.LoginPage(pages,conn), true, false)

				if err := app.SetRoot(pages, true).Run(); err != nil{
					panic(err)
				}
}
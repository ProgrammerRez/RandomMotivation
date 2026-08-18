package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)


func initialModel() MainMenu{
	return MainMenu{
		options: []string{"sign up", "log in", "chat"},
		cursor: 0,
	}
}

// Init Func
func (m MainMenu) Init() tea.Cmd{
	return nil
}


func (m MainMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd){

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String(){
		case "q":
			return m, tea.Quit

		case "up":
			if m.cursor > 0{
				m.cursor--
			}

		case "down":
			if m.cursor < len(m.options)- 1{
				m.cursor++
			}
		
		case "enter":
			return m, tea.Quit
		}
	}
	return m, nil
}


func (m MainMenu) View() tea.View {
	s := " Select an Option: \n"
	for i, choice := range m.options{

		cursor := " "

		if m.cursor == i {
			cursor = ">"
		}
		s += fmt.Sprintf("%s [%s]\n", cursor, choice)
	}
	s += "\nPress q to quit.\n"

	return tea.NewView(s)
}


func main(){
	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil{
		fmt.Printf("Alas, there's been an error: %v", err)
        os.Exit(1)
	}
}
package main

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	tview "github.com/rivo/tview"
)

// Selection Modal
type Selection struct{
	options []string
	onSelect func(index int, option string)
	current_option int
	*tview.Box
}

// Returns Selection List Object
func InitSelectionList(options []string, onSelect func(index int, option string)) *Selection{
	return &Selection{
		Box: tview.NewBox(),
		options: options,
		onSelect: onSelect,
	}
}

// Draws onto Screen
func (list *Selection) Draw(screen tcell.Screen){
	list.Box.DrawForSubclass(screen , list)

	x,y, width, height := list.GetInnerRect()

	for index, option := range list.options {
		if index >= height{
			break
		}
		radioButton := "\u25ef" // Unc

		if index == list.current_option{
			radioButton = "\u25c9"
		}

		line := fmt.Sprintf(`%s[white]  %s`, radioButton, option)
		tview.Print(screen, line, x, y+index, width, tview.AlignLeft, tcell.ColorYellow)
	}
}

// Handles Keyboard Input Logic
func (list *Selection) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {

	return list.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		switch event.Key(){
		case tcell.KeyUp:
			if  list.current_option < 0{
				list.current_option = 0
			}
			list.current_option--
		
		case tcell.KeyDown:
			if list.current_option >= len(list.options){
				list.current_option = len(list.options)-1
			}
			list.current_option++
		
		case tcell.KeyEnter:
			if list.onSelect != nil && list.current_option >= 0 && list.current_option < len(list.options){
				list.onSelect(list.current_option, list.options[list.current_option])
			}
		}

	})
}

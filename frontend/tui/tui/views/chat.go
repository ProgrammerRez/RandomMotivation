package views

import (
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
)

// Chat Model

type ChatModel struct{
	History		[]string
	Viewport 	viewport.Model
	Textarea 	textarea.Model
}

// Outputs New Chat Model
func NewChatModel() ChatModel{

	ta := textarea.New()
	ta.Placeholder = "Type a message.... "
	ta.Focus()
	ta.SetHeight(3)

	vp := viewport.New()
	vp.SetContent("Welcome to the Chat")

	return ChatModel{
		History: 	[]string{},
		Textarea: 	ta,
		Viewport: 	vp,
	}
}

// Renders Page

func (c *ChatModel) View(boxStyle lipgloss.Style) string{

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		c.Viewport.View(),
		c.Textarea.View(),
	)

	return boxStyle.Copy().Render(content)
}
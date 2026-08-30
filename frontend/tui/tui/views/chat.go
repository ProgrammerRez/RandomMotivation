package views

import (
	"strings"

	"charm.land/lipgloss/v2"

	// These must be the v2 builds (charm.land/bubbles/v2/...), matching
	// the v2 bubbletea/lipgloss already used across the app. The old
	// github.com/charmbracelet/bubbles/... (v1) components internally
	// switch on the v1 tea.KeyMsg type, but a v2 tea.Program only ever
	// sends v2's tea.KeyPressMsg - a different type. That mismatch meant
	// every keystroke silently failed to match inside the v1 component's
	// own Update(), so nothing you typed ever showed up on screen.
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
)

type ChatModel struct {
	Messages []string
	Viewport viewport.Model
	Textarea textarea.Model
	Err      error
}

func NewChatModel() ChatModel {
	ta := textarea.New()
	ta.Placeholder = "Type a message..."
	ta.Focus()
	// v2 dropped the exported Height/Width fields in favor of methods,
	// so this has to be a call, not a plain field assignment.
	ta.SetHeight(3)

	// v2's viewport.New takes functional options instead of the old
	// positional (width, height) pair.
	vp := viewport.New(viewport.WithWidth(60), viewport.WithHeight(10))
	vp.SetContent("Welcome to the Chat\n")

	return ChatModel{
		Messages: []string{},
		Textarea: ta,
		Viewport: vp,
	}
}

type ChatResponseMsg string

// Err is exported so main.go (package main) can read it off ChatErrMsg
// when handling a failed /chat request.
type ChatErrMsg struct {
	Err error
}

func (c *ChatModel) SetMessages(messages []string) {
	c.Messages = messages
	c.Viewport.SetContent(strings.Join(c.Messages, "\n"))
	c.Viewport.GotoBottom()
}

func (c *ChatModel) View(boxStyle lipgloss.Style) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		c.Viewport.View(),
		c.Textarea.View(),
	)

	// boxStyle is passed in by value, so this function already gets its
	// own independent copy - rendering from it can't mutate the caller's
	// shared style. The old .Copy() call before Render was redundant for
	// the same reason lipgloss deprecated it: Style has no mutable shared
	// state to protect against in the first place.
	return boxStyle.Render(content)
}
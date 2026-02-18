package main

import (
	// "fmt"
	"agent-tui/components"
	"github.com/charmbracelet/bubbles/viewport"
	// "github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"time"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
		cmds  []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle menu navigation when menu is open
		if m.showMenu {
			switch msg.Type {
			case tea.KeyEsc:
				m.showMenu = false
				m.textInput.Reset()
			case tea.KeyUp:
				if m.menuSelection > 0 {
					m.menuSelection--
				}
			case tea.KeyDown:
				if m.menuSelection < len(components.MenuItems)-1 {
					m.menuSelection++
				}
			case tea.KeyEnter:
				// Execute selected command
				selectedCmd := components.MenuItems[m.menuSelection].Command
				m.messages = append(m.messages, Message{
					Type:      UserMessage,
					Content:   "Command: " + selectedCmd,
					Sender:    "You",
					Timestamp: time.Now(),
				})
				m.showMenu = false
			}
			return m, tea.Batch(cmds...)
		}

		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			content := m.textInput.Value()
			if content != "" {
				m.messages = append(m.messages, Message{
					Type:      UserMessage,
					Content:   content,
					Sender:    "You",
					Timestamp: time.Now(),
				})
				m.viewport.GotoBottom()
			}
		case tea.KeyRunes:
			// Check if user typed '/'
			if len(msg.Runes) == 1 && msg.Runes[0] == '/' {
				m.showMenu = true
				m.menuSelection = 0
			}
		}

	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height

		if !m.ready {
			// Initialize viewport with terminal dimensions
			m.viewport = viewport.New(msg.Width, msg.Height)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height
		}
	}

	m.textInput, tiCmd = m.textInput.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)

	cmds = append(cmds, tiCmd, vpCmd)
	return m, tea.Batch(cmds...)
}

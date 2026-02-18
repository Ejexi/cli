package main

import (
	// "fmt"
	"agent-tui/components"
	"agent-tui/styles"
	"github.com/charmbracelet/lipgloss"
	"os"
	"strings"
)

var (
	windowStyle = lipgloss.NewStyle().
		Background(styles.Black).
		Foreground(styles.White)
)

func (m model) View() string {
	if !m.ready {
		return "\n  Initializing DuckOps..."
	}
	cwd, _ := os.Getwd()
	// Check minimum terminal size
	if m.terminalWidth < MinTerminalWidth || m.terminalHeight < MinTerminalHeight {
		return lipgloss.NewStyle().
			Background(styles.Black).
			Foreground(styles.White).
			Width(m.terminalWidth).
			Height(m.terminalHeight).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Terminal too small\nPlease resize to at least 80x20")
	}
	// Render header and footer with terminal width to get accurate heights
	header := components.HeaderView(m.terminalWidth, m.logo, "v0.1.0", "ADMIN")
	footer := components.FooterView(m.terminalWidth, m.textInput.View(), cwd)

	// Calculate heights dynamically after rendering
	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)

	// Calculate available space for main content
	availableHeight := m.terminalHeight - headerHeight - footerHeight

	// Ensure viewport has correct dimensions
	m.viewport.Width = m.terminalWidth

	var mainContent string
	if len(m.messages) == 0 {
		intro := components.Intro()
		// Place intro in the available space, filling with black background
		mainContent = lipgloss.Place(
			m.terminalWidth,
			availableHeight,
			lipgloss.Left,
			lipgloss.Top,
			intro,
			lipgloss.WithWhitespaceBackground(styles.Black),
		)
	} else {
		m.viewport.Height = availableHeight
		// Render messages with styling
		var renderedMessages []string
		for _, msg := range m.messages {
			msgComponent := components.Message{
				Type:      int(msg.Type),
				Content:   msg.Content,
				Sender:    msg.Sender,
				Timestamp: msg.Timestamp,
			}
			renderedMessages = append(renderedMessages, components.RenderMessage(msgComponent, m.terminalWidth))
		}
		m.viewport.SetContent(strings.Join(renderedMessages, "\n"))
		mainContent = lipgloss.NewStyle().
			Background(styles.Black).
			Height(availableHeight).
			MaxHeight(availableHeight).
			Render(m.viewport.View())
	}

	// If menu is open, we need to overlay it above the footer
	if m.showMenu {
		menu := components.Menu(m.menuSelection)
		menuHeight := lipgloss.Height(menu)

		// Adjust main content height to accommodate menu overlay
		adjustedHeight := availableHeight - menuHeight

		var mainContentWithMenu string
		if len(m.messages) == 0 {
			intro := components.Intro()
			mainContentWithMenu = lipgloss.Place(
				m.terminalWidth,
				adjustedHeight,
				lipgloss.Left,
				lipgloss.Top,
				intro,
				lipgloss.WithWhitespaceBackground(styles.Black),
			)
		} else {
			m.viewport.Height = adjustedHeight
			// Render messages with styling
			var renderedMessages []string
			for _, msg := range m.messages {
				msgComponent := components.Message{
					Type:      int(msg.Type),
					Content:   msg.Content,
					Sender:    msg.Sender,
					Timestamp: msg.Timestamp,
				}
				renderedMessages = append(renderedMessages, components.RenderMessage(msgComponent, m.terminalWidth))
			}
			m.viewport.SetContent(strings.Join(renderedMessages, "\n"))
			mainContentWithMenu = lipgloss.NewStyle().
				Background(styles.Black).
				Height(adjustedHeight).
				MaxHeight(adjustedHeight).
				Render(m.viewport.View())
		}

		// Create a full-width black row with menu positioned on the left
		menuRow := lipgloss.Place(
			m.terminalWidth,
			menuHeight,
			lipgloss.Left,
			lipgloss.Top,
			menu,
			lipgloss.WithWhitespaceBackground(styles.Black),
		)

		// Layout with menu overlaying above footer
		return lipgloss.NewStyle().
			Background(styles.Black).
			Width(m.terminalWidth).
			Height(m.terminalHeight).
			Render(lipgloss.JoinVertical(
				lipgloss.Left,
				header,
				mainContentWithMenu,
				menuRow,
				footer,
			))
	}

	// Standard layout without menu
	return lipgloss.NewStyle().
		Background(styles.Black).
		Width(m.terminalWidth).
		Render(lipgloss.JoinVertical(lipgloss.Left, header, mainContent, footer))
}

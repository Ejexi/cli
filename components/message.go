package components

import (
	"agent-tui/styles"
	"github.com/charmbracelet/lipgloss"
	"time"
)

// Message represents a chat message
type Message struct {
	Type      int
	Content   string
	Sender    string
	Timestamp time.Time
}

// Message type constants
const (
	UserMessage = iota
	AIMessage
)

// RenderMessage renders a message based on its type with given width
func RenderMessage(msg Message, width int) string {
	switch msg.Type {
	case UserMessage:
		return renderUserMessage(msg, width)
	case AIMessage:
		return renderAIMessage(msg, width)
	}
	return ""
}

func renderUserMessage(msg Message, width int) string {
	// Format timestamp as HH:MM
	timeStr := msg.Timestamp.Format("15:04")
	styledSender := lipgloss.NewStyle().Foreground(styles.White).Background(styles.Black).Render(msg.Sender)
	// Create header text: "You  HH:MM" with proper spacing
	styledtime := lipgloss.NewStyle().Foreground(styles.Gray).Background(styles.Black).Render("  " + timeStr)
	headerText := styledSender + styledtime

	// Apply header style and ensure full width with black background
	header := lipgloss.NewStyle().
		Background(styles.Black).
		Foreground(styles.LightGray).
		Bold(true).
		Padding(1, 1).
		Width(width).
		Render(headerText)

	content := styles.UserMessageStyle.Width(width).Render(msg.Content)
	return lipgloss.JoinVertical(lipgloss.Left, header, content, "")
}

func renderAIMessage(msg Message, width int) string {
	header := styles.AIMessageHeaderStyle.Width(width).Render(msg.Sender)
	content := styles.AIMessageStyle.Width(width).Render(msg.Content)
	return lipgloss.JoinVertical(lipgloss.Left, header, content, "")
}

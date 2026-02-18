package main

import (
	// "fmt"
	// "strings"
	"agent-tui/styles"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"time"
)

// Height constants removed - now calculated dynamically in view.go
const BrailleOffset = 0x2800

// Minimum terminal dimensions
const (
	MinTerminalWidth  = 40
	MinTerminalHeight = 40
)

// Message types for chat
type MessageType int

const (
	UserMessage MessageType = iota
	AIMessage
)

type Message struct {
	Type      MessageType
	Content   string
	Sender    string
	Timestamp time.Time
}

var BrailleMasks = [4][2]int{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

type model struct {
	viewport       viewport.Model
	ready          bool
	logo           string
	textInput      textinput.Model
	messages       []Message
	showIntru      bool
	err            error
	terminalWidth  int
	terminalHeight int
	showMenu       bool
	menuSelection  int
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Type a prompt..."
	ti.Focus()
	ti.CharLimit = 2000
	ti.TextStyle.Background(styles.Black)

	// Set black background for textinput
	blackBgWhiteFg := lipgloss.NewStyle().
		Background(styles.Black).
		Foreground(styles.White)

	// Set textinput styles
	ti.PromptStyle = blackBgWhiteFg
	ti.TextStyle = blackBgWhiteFg
	ti.Cursor.Style = blackBgWhiteFg
	ti.PlaceholderStyle = lipgloss.NewStyle().
		Foreground(styles.Gray).
		Background(styles.Black).
		BorderBackground(styles.Black)

	// Set completion style to ensure no broken backgrounds
	ti.CompletionStyle = lipgloss.NewStyle().Background(styles.Black)

	ti.PlaceholderStyle = lipgloss.NewStyle().
		Foreground(styles.LightGray).
		Background(styles.Black).
		BorderBackground(styles.Black)

	renderedLogo, err := RenderImageToBraille("assets/logo.png", 45, 5)
	if err != nil {
	}
	return model{
		textInput:     ti,
		logo:          renderedLogo,
		messages:      []Message{},
		err:           nil,
		showMenu:      false,
		menuSelection: 0,
	}
}
func (m model) Init() tea.Cmd {
	return textinput.Blink
}

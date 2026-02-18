package styles

import (
	"fmt"
	"github.com/charmbracelet/lipgloss"
)

var (
	White                  = lipgloss.Color("#FFFFFF")
	Black                  = lipgloss.Color("#010101")
	DarkGray               = lipgloss.Color("#1a1a1a")
	Gray                   = lipgloss.Color("#333333")
	LightGray              = lipgloss.Color("#7d7d7d")
	UserMessageColor       = lipgloss.Color("#0B0E1B")
	UserMessageBorderColor = lipgloss.Color("#6B83FF")
	Main                   = lipgloss.NewStyle().Background(Black).Foreground(White).Padding(0).Margin(0)

	HeaderStyle    = lipgloss.NewStyle().Background(Black)
	SubHeaderStyle = lipgloss.NewStyle().
			Foreground(White).
			Background(Black).
			Width(45).
			Bold(true)
	WindowStyle = lipgloss.NewStyle().
			Background(lipgloss.Color(Black)).
			Foreground(lipgloss.Color(Gray))

	HeaderSpaceStyle = lipgloss.NewStyle().
				Background(Black).
				PaddingTop(1).
				PaddingBottom(1)

	HeaderSeparatorStyle = lipgloss.NewStyle().
				Foreground(DarkGray).
				Background(Black)

	FooterCwdStyle = lipgloss.NewStyle().
			Background(Black).
			Foreground(Gray)

	FooterShellStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray)

	FooterCommandStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray)

	FooterShortcutsStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray)

	FooterEnterStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray)

	FooterSeparatorStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray)

	FooterLineStyle = lipgloss.NewStyle().
			Background(Black).
			Foreground(DarkGray)

	FooterContainerStyle = lipgloss.NewStyle().
				Background(Black).
				Padding(1, 1)

	HeaderStatusStyle = lipgloss.NewStyle().
				Foreground(White).
				Background(Black).
				BorderStyle(lipgloss.NormalBorder()).
				BorderLeft(true).
				BorderRight(true).
				BorderTop(true).
				BorderBottom(true).
				BorderBackground(Black).
				Padding(0, 1).
				Bold(true)

	HeaderUserStyle = lipgloss.NewStyle().
			Foreground(Gray).
			Background(Black).
			PaddingTop(1).
			PaddingBottom(1).
			PaddingLeft(1).
			PaddingRight(2)

	HeaderInfoStyle = lipgloss.NewStyle().
			Foreground(Gray).
			Background(Black).
			PaddingTop(1).
			PaddingBottom(1).
			PaddingLeft(2).
			PaddingRight(2)

	IntroSubtleStyle = lipgloss.NewStyle().
				Foreground(LightGray).
				Background(Black)

	IntroCmdStyle = lipgloss.NewStyle().
			Foreground(White).
			Background(Black)

	// Intro column styles without borders (borders moved to container)
	IntroColumnStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Background(Black).
				PaddingBottom(1)

	IntroRightColumnStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Background(Black).
				PaddingBottom(1)

	// Container for intro columns with border
	IntroContainerStyle = lipgloss.NewStyle().
				Background(Black).
				Border(lipgloss.NormalBorder(), false, false, true, false).
				BorderForeground(Gray).
				BorderBackground(Black).
				Padding(0, 0)

	IntroHeaderStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(White).
				Width(97).
				MarginLeft(2).
				MarginBottom(1).
				Border(lipgloss.NormalBorder()).
				BorderBackground(Black).
				BorderForeground(Gray).
				BorderLeft(false).
				BorderTop(false).
				BorderRight(false).
				BorderBottom(true)

	MenuContainerStyle = lipgloss.NewStyle().
				Background(Black).
				Border(lipgloss.NormalBorder()).
				BorderForeground(Gray).
				BorderBackground(Black).
				Width(MenuWidth).
				Padding(0, 1)
	MenuItemStyle = lipgloss.NewStyle().
			Background(Black).
			Foreground(White).
			Width(MenuWidth-4). // Fill full width minus padding/border
			Padding(0, 1)
	MenuSelectedStyle = lipgloss.NewStyle().
				Background(Gray).
				Foreground(White).
				Width(51).
				Padding(0, 3).
				Bold(true)
	MenuTitleStyle = lipgloss.NewStyle().
			Background(Black).
			Foreground(LightGray).
			Padding(0, 1).
			Underline(true)

	// Black background wrapper for gaps and empty content
	BlackBgStyle = lipgloss.NewStyle().Background(Black)

	MenuWidth = 55

	// Message styles
	UserMessageStyle = lipgloss.NewStyle().
				Background(UserMessageColor).
				Foreground(White).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderBackground(Black).
				BorderForeground(UserMessageBorderColor).
				Padding(1, 2)

	UserMessageHeaderStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(White).
				Bold(true).
				Padding(1, 1)

	UserMessageTimestampStyle = lipgloss.NewStyle().
					Background(Black).
					Foreground(Gray).
					Padding(0, 1)

	AIMessageStyle = lipgloss.NewStyle().
			Background(Black).
			Foreground(White).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Gray).
			BorderBackground(Black).
			Padding(1, 2)

	AIMessageHeaderStyle = lipgloss.NewStyle().
				Background(Black).
				Foreground(Gray).
				Bold(true).
				Padding(0, 1)
)

func HeaderLogoStyle(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(Black).
		Width(width).
		Align(lipgloss.Center).
		PaddingTop(2)
}

func HeaderBottomBarStyle(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(Black).
		Width(width)
}

func FooterSpaceStyle() lipgloss.Style {
	return lipgloss.NewStyle().Background(Black)
}
func RenderRow(cmd, desc string) string {
	content := fmt.Sprintf(
		"%s%s",
		IntroCmdStyle.Render(cmd),
		IntroSubtleStyle.Render(desc),
	)

	return lipgloss.NewStyle().
		Background(Black).
		Width(45).
		Render(content)
}

package components

import (
	"agent-tui/styles"
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

func FooterView(width int, inputView string, currentDir string) string {
	inputBox := lipgloss.PlaceHorizontal(
		width,
		lipgloss.Left,
		lipgloss.NewStyle().
			Background(styles.Black).
			Foreground(styles.White).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(styles.Gray).
			BorderBackground(styles.Black).
			Padding(1, 2).
			Width(width-2).
			Render(inputView),
		lipgloss.WithWhitespaceBackground(styles.Black),
	)
	leftPart := styles.FooterCwdStyle.Render(fmt.Sprintf("cwd: %s", currentDir))
	shellText := styles.FooterShellStyle.Render("$ shell")
	commandsText := styles.FooterCommandStyle.Render("/commands")
	shortcutsText := styles.FooterShortcutsStyle.Render("ctrl+s shortcuts")
	enterText := styles.FooterEnterStyle.Render("ENTER to run")

	separator := styles.FooterSeparatorStyle.Render(" | ")

	rightPart := lipgloss.JoinHorizontal(lipgloss.Top,
		shellText, separator,
		commandsText, separator,
		shortcutsText, separator,
		enterText,
	)

	spaceWidth := width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart) - 2
	if spaceWidth < 0 {
		spaceWidth = 0
	}

	spaceStr := styles.FooterSpaceStyle().Render(strings.Repeat(" ", spaceWidth))

	bottomInfo := lipgloss.JoinHorizontal(lipgloss.Top,
		leftPart,
		spaceStr,
		rightPart,
	)

	styledInfo := styles.FooterContainerStyle.Width(width).Render(bottomInfo)

	separatorLine := styles.FooterLineStyle.Render(strings.Repeat("─", width))

	return lipgloss.JoinVertical(lipgloss.Left,
		inputBox,
		separatorLine,
		styledInfo,
	)
}

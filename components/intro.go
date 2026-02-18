package components

import (
	"fmt"
	"strings"

	"agent-tui/styles"
	"github.com/charmbracelet/lipgloss"
)

func Intro() string {
	header := styles.IntroHeaderStyle.Render(
		"Modes:\n\n" +
			"• Type '/' to browse available commands\n" + "\n" +
			"• Type '!' to run a command directly\n" + "\n" +
			"• Or just start typing to ask the AI\n",
	)

	leftContent := lipgloss.JoinVertical(lipgloss.Left,
		styles.SubHeaderStyle.Render("Type '/' to browse commands:"),
		"",
		renderLeftRow("/help", "          Show all available commands"),
		renderLeftRow("/status", "        Show workspace status"),
		renderLeftRow("/projects", "      List accessible projects"),
		renderLeftRow("/scan", "          Manage security scans"),
		renderLeftRow("/vuln", "          View vulnerabilities"),
		renderLeftRow("/clear", "         Clear the screen"),
		renderLeftRow("/logout", "        Sign out"),
	)

	rightContent := lipgloss.JoinVertical(lipgloss.Left,
		styles.SubHeaderStyle.Render("Type '!' to run commands directly:"),
		"",
		renderRightRow("!help"),
		renderRightRow("!status"),
		renderRightRow("!projects"),
		renderRightRow("!pipelines"),
		renderRightRow("!scan backend-api-service"),
		renderRightRow("!vuln critical"),
		renderRightRow("!reports generate"),
	)

	// Calculate dynamic separator height
	leftHeight := lipgloss.Height(leftContent)
	rightHeight := lipgloss.Height(rightContent)
	maxHeight := leftHeight
	if rightHeight > maxHeight {
		maxHeight = rightHeight
	}

	// Create vertical separator with dynamic height
	separator := lipgloss.NewStyle().
		Background(styles.Black).
		Foreground(styles.Gray).
		Render(strings.Repeat("│\n", maxHeight))

	// Join columns with separator, then wrap in container with border
	columnsContent := lipgloss.JoinHorizontal(lipgloss.Top,
		styles.IntroColumnStyle.Render(leftContent),
		separator,
		styles.IntroRightColumnStyle.Render(rightContent),
	)

	columns := styles.IntroContainerStyle.Render(columnsContent)

	content := lipgloss.JoinVertical(lipgloss.Left, header, columns)

	return lipgloss.NewStyle().
		Background(styles.Black).
		Render(content)
}

func renderLeftRow(cmd, desc string) string {
	content := fmt.Sprintf(
		"%s%s",
		styles.IntroCmdStyle.Render(cmd),
		styles.IntroSubtleStyle.Render(desc),
	)

	return lipgloss.NewStyle().
		Background(styles.Black).
		Width(45).
		Render(content)
}
func renderRightRow(cmd string) string {
	content := fmt.Sprintf(
		"%s",
		styles.IntroCmdStyle.Render(cmd),
	)

	return lipgloss.NewStyle().
		Background(styles.Black).
		Width(45).
		Render(content)
}

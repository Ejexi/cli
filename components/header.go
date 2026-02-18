package components

import (
	"agent-tui/styles"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

func HeaderView(width int, logoImg string, version string, user string) string {

	centeredLogo := styles.HeaderLogoStyle(width).Render(logoImg)

	vText := styles.HeaderInfoStyle.Render("DuckOps " + version)
	status := styles.HeaderStatusStyle.Render("● ONLINE")
	uText := styles.HeaderUserStyle.Render("USER: " + strings.ToUpper(user))
	rightSide := lipgloss.JoinHorizontal(lipgloss.Bottom, status, uText)

	calcSpace := width - lipgloss.Width(vText) - lipgloss.Width(rightSide)
	if calcSpace < 0 {
		calcSpace = 0
	}

	spaceStr := styles.HeaderSpaceStyle.Render(strings.Repeat(" ", calcSpace))

	bottomBarContent := lipgloss.JoinHorizontal(lipgloss.Bottom, vText, spaceStr, rightSide)
	bottomBar := styles.HeaderBottomBarStyle(width).Render(bottomBarContent)

	separator := styles.HeaderSeparatorStyle.Render(strings.Repeat("─", width))

	return styles.HeaderStyle.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		centeredLogo,
		bottomBar,
		separator,
	))
}

package components

import (
	"agent-tui/styles"
	"github.com/charmbracelet/lipgloss"
)

// MenuItems is the list of available commands
type MenuItem struct {
	Command     string
	Description string
}

var MenuItems = []MenuItem{
	{Command: "/help", Description: "         - Show all available commands"},
	{Command: "/status", Description: "       - Show workspace status"},
	{Command: "/projects", Description: "     - List accessible projects"},
	{Command: "/scan", Description: "         - Manage security scans"},
	{Command: "/vuln", Description: "         - View vulnerabilities"},
	{Command: "/clear", Description: "        - Clear the screen"},
	{Command: "/logout", Description: "       - Sign out"},
}

// Menu renders the command menu with the selected item highlighted
func Menu(selectedIndex int) string {
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(MenuItems) {
		selectedIndex = len(MenuItems) - 1
	}

	// Build menu items
	var items []string

	for i, item := range MenuItems {
		line := item.Command + item.Description
		if i == selectedIndex {
			items = append(items, styles.MenuSelectedStyle.Render(line))
		} else {
			items = append(items, styles.MenuItemStyle.Render("  "+line))
		}
	}

	content := lipgloss.JoinVertical(lipgloss.Left, items...)
	return styles.MenuContainerStyle.Render(content)
}

// GetMenuHeight returns the height of the menu for positioning
func GetMenuHeight() int {
	// Title + empty line + menu items + padding
	return len(MenuItems) + 4
}

// GetMenuWidth returns the fixed width of the menu
func GetMenuWidth() int {
	return styles.MenuWidth
}

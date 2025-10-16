package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m model) View() string {
	header := titleStyle.Render("Sutra RSS Reader") + "\n"
	status := ""
	if m.loading {
		status = statusStyle.Render("Loading feeds...")
	} else if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
		status = errStyle.Render(fmt.Sprintf("Error: %v", m.err))
	} else {
		status = statusStyle.Render(fmt.Sprintf("%d items * press r to refresh", len(m.list.Items())))
	}

	body := m.list.View()

	detail := ""
	sel, ok := m.list.SelectedItem().(entryItem)
	if ok {
		detail = detailStyle.Render(fmt.Sprintf("%s\n\n%s\n\nLink: %s\nFeed: %s\nPublished: %s",
			boldBlue.Render(sel.title),
			stripHTML(sel.description),
			sel.link,
			sel.feedtitle,
			sel.published,
		))
	} else {
		detail = detailStyle.Render("No item selected")
	}

	combined := lipgloss.JoinHorizontal(lipgloss.Top, body, detail)

	help := miniHelpStyle.Render("↑/↓ to move • ENTER open • r refresh • q quit")
	return fmt.Sprintf("%s\n%s\n\n%s\n\n%s\n", header, status, combined, help)
}

func stripHTML(s string) string {
	out := s
	replacements := []struct{ a, b string }{
		{"<br>", "\n"},
		{"<br/>", "\n"},
		{"<p>", ""},
		{"</p>", "\n"},
		{"&nbsp;", " "},
	}

	for _, r := range replacements {
		out = strings.ReplaceAll(out, r.a, r.b)
	}

	if len(out) > 800 {
		out = out[:800] + "..."
	}

	return out
}

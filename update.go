package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/pkg/browser"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.loading = true
			m.err = nil
			return m, fetchFeedsCmd(m.feedURLs)
		case "enter":
			i, ok := m.list.SelectedItem().(entryItem)
			if ok && i.Link != "" {
				_ = browser.OpenURL(i.Link)
			}
			return m, nil
		}
	}
}

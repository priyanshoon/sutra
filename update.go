package main

import (
	"github.com/charmbracelet/bubbles/list"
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
			if ok && i.link != "" {
				_ = browser.OpenURL(i.link)
			}
			return m, nil
		}

	case itemMsg:
		m.loading = false
		items := make([]list.Item, 0, len(msg))
		for _, it := range msg {
			items = append(items, it)
		}

		m.list.SetItems(items)
		m.err = nil
		return m, nil

	case errMsg:
		m.loading = false
		m.err = msg
		return m, nil
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

package main

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFA500"))
	statusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C6C6C"))
	detailStyle   = lipgloss.NewStyle().Padding(1, 2)
	miniHelpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9EA6B2"))
	boldBlue      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FD7FF"))
)

func initialModel() model {
	const defaultWidth = 60
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), defaultWidth, 20)
	l.Title = "Sutra - press r to refresh * ENTER to open * q to quit"
	// l.AdditionalShortHelpKeys = func() []keyBinder { return nil } // keep default keys
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)
	l.DisableQuitKeybindings()

	return model{
		list:     l,
		loading:  true,
		feedURLs: feedURLs,
	}
}

package main

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type entryItem struct {
	title       string
	description string
	link        string
	published   string
	feedtitle   string
}

func (e entryItem) Title() string {
	return e.title
}

func (e entryItem) Description() string {
	return e.description
}

func (e entryItem) FilterValue() string {
	return e.title + " " + e.description
}

type model struct {
	list     list.Model
	loading  bool
	err      error
	feedURLs []string
}

type itemMsg []list.Item
type errMsg error

func (m model) Init() tea.Cmd {
	return fetchFeedsCmd(m.feedURLs)
}

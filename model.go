package main

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type entryItem struct {
	Title       string
	Description string
	Link        string
	Published   string
	FeedTitle   string
}

func (e entryItem) Title() string {
	return e.Title
}

func (e entryItem) Description() string {
	return e.Description
}

func (e entryItem) FilterValue() string {
	return e.Title + " " + e.Description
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

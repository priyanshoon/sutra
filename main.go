package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	choices  []string
	rssList  []string
	cursor   int
	selected map[int]struct{}
}

func initialModel() model {
	return model{
		choices:  []string{"buy carrot", "buy celery", "buy apple", "buy watermelon"},
		rssList:  []string{"this is me the blog", "this is me not the blog", "this is the end of the world"},
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		// The "enter" key and the spacebar (a literal space) toggle
		// the selected state for the item that the cursor is pointing at.
		case "enter", " ":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

var baseStyle = lipgloss.NewStyle().BorderStyle(lipgloss.ThickBorder()).
	BorderForeground(lipgloss.Color("240"))

var selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("#7D56F4"))

func (m model) View() string {
	// The header
	s := "What should we buy at the market?\n\n"
	p := "\n"

	for _, blog := range m.rssList {
		p += fmt.Sprintf("%s\n", blog)
	}

	// Iterate over our choices
	for i, choice := range m.choices {

		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}

		// Is this choice selected?
		checked := " " // not selected
		row := fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)

		if _, ok := m.selected[i]; ok {
			checked = "x" // selected!
			row = fmt.Sprintf("%s [%s] %s\n", cursor, checked, selectedStyle.Render(choice))
		}

		s += row
	}

	// The footer
	s += "\nPress q to quit.\n"

	// Send the UI for rendering
	return baseStyle.Render(s, p)
}

func main() {

	// backend.PrintRss()

	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

type model struct {
	textInput     textinput.Model
	allItems      []Bookmark
	filteredItems []Bookmark
	cursor        int
	selected      *Bookmark
	quitting      bool
}

func initialModel(bookmarks []Bookmark) model {

	ti := textinput.New()
	ti.Placeholder = "Filter bookmarks..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	return model{
		textInput:     ti,
		allItems:      bookmarks,
		filteredItems: bookmarks,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.filteredItems) > 0 && m.cursor >= 0 && m.cursor < len(m.filteredItems) {
				m.selected = &m.filteredItems[m.cursor]
				m.quitting = true
				return m, tea.Quit
			}

		case tea.KeyUp, tea.KeyCtrlP:
			if m.cursor > 0 {
				m.cursor--
			}

		case tea.KeyDown, tea.KeyCtrlN:
			if m.cursor < len(m.filteredItems)-1 {
				m.cursor++
			}
		}
	}

	m.textInput, cmd = m.textInput.Update(msg)
	m.filterItems()
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		if m.selected != nil {
			return fmt.Sprintf("Opening %s...\n", m.selected.Name)
		}
		return ""
	}

	var b strings.Builder
	b.WriteString("Find a bookmark:\n")
	b.WriteString(m.textInput.View())
	b.WriteString("\n\n")

	for i, item := range m.filteredItems {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		b.WriteString(fmt.Sprintf("%s %s\n%s\n", cursor, item.Name, item.Description))
		b.WriteString("------------------------------\n")
	}

	b.WriteString("\n(Use arrow keys to navigate, enter to select, esc to quit)\n")

	return b.String()
}

func (m *model) filterItems() {
	filterQuery := m.textInput.Value()

	if filterQuery == "" {
		m.filteredItems = m.allItems
		return
	}

	searchableItems := make([]string, len(m.allItems))
	for i, item := range m.allItems {
		searchableItems[i] = fmt.Sprintf("%s %s %s", item.Name, item.URL, item.Description)
	}

	matches := fuzzy.Find(filterQuery, searchableItems)

	var filtered []Bookmark
	for _, match := range matches {
		filtered = append(filtered, m.allItems[match.Index])
	}

	m.filteredItems = filtered
	if m.cursor >= len(m.filteredItems) {
		if len(m.filteredItems) > 0 {
			m.cursor = len(m.filteredItems) - 1
		} else {
			m.cursor = 0
		}
	}
}

func RunTUI(bookmarks []Bookmark) (*Bookmark, error) {
	p := tea.NewProgram(initialModel(bookmarks))

	m, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("error running TUI: %w", err)
	}

	finalModel, ok := m.(model)
	if !ok {
		return nil, fmt.Errorf("could not assert final model")
	}

	return finalModel.selected, nil
}

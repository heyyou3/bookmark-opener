package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

var (
	selectedItemStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	unselectedItemStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	descriptionStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

type model struct {
	textInput     textinput.Model
	allItems      []Bookmark
	filteredItems []Bookmark
	cursor        int
	selected      *Bookmark
	quitting      bool
	listHeight    int
	listWidth     int
	viewportOffset int
}

func initialModel(bookmarks []Bookmark) (model, error) {

	ti := textinput.New()
	ti.Placeholder = "Filter bookmarks..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	m := model{
		textInput:     ti,
		allItems:      bookmarks,
		filteredItems: bookmarks,
		viewportOffset: 0,
	}

	// Initial window size detection
	// Will be updated dynamically by WindowSizeMsg
	return m, nil
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tea.EnterAltScreen, tea.HideCursor)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.listWidth = msg.Width
		// Reserve some lines for the input, prompt, and instructions
		m.listHeight = msg.Height - 7
		if m.listHeight < 0 {
			m.listHeight = 0
		}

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

	// Update viewport offset
	// If cursor is above viewport, scroll up
	if m.cursor < m.viewportOffset {
		m.viewportOffset = m.cursor
	}
	// If cursor is below viewport, scroll down
	if m.cursor >= m.viewportOffset+m.listHeight {
		m.viewportOffset = m.cursor - m.listHeight + 1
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

	// Render only visible items
	end := m.viewportOffset + m.listHeight
	if end > len(m.filteredItems) {
		end = len(m.filteredItems)
	}

	for i := m.viewportOffset; i < end; i++ {
		item := m.filteredItems[i]
		var line string
		if i == m.cursor {
			line = selectedItemStyle.Render(fmt.Sprintf("> %s", item.Name))
		} else {
			line = unselectedItemStyle.Render(fmt.Sprintf("  %s", item.Name))
		}
		description := descriptionStyle.Render(fmt.Sprintf("    %s", item.Description))
		b.WriteString(fmt.Sprintf("%s\n%s\n", line, description))
	}

	// Add scroll indicators
	if m.viewportOffset > 0 {
		b.WriteString("  ▲\n")
	} else {
		b.WriteString("\n")
	}

	if end < len(m.filteredItems) {
		b.WriteString("  ▼\n")
	} else {
		b.WriteString("\n")
	}

	b.WriteString("\n(Use arrow keys to navigate, enter to select, esc to quit)\n")

	return b.String()
}

func (m *model) filterItems() {
	filterQuery := m.textInput.Value()

	if filterQuery == "" {
		m.filteredItems = m.allItems
		m.cursor = 0 // Reset cursor on empty filter
		m.viewportOffset = 0 // Reset viewport on empty filter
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
	// Adjust cursor and viewport if filtered items change
	if m.cursor >= len(m.filteredItems) {
		if len(m.filteredItems) > 0 {
			m.cursor = len(m.filteredItems) - 1
		} else {
			m.cursor = 0
		}
	}
	m.viewportOffset = 0 // Reset viewport when filter changes
}

func RunTUI(bookmarks []Bookmark) (*Bookmark, error) {
	initial, err := initialModel(bookmarks)
	if err != nil {
		return nil, fmt.Errorf("error initializing TUI model: %w", err)
	}

	p := tea.NewProgram(initial)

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

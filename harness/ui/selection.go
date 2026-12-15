package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type selectionDialog struct {
	title   string
	options []string
	index   int
	active  bool
}

func newSelectionDialog() selectionDialog {
	return selectionDialog{}
}

func (s *selectionDialog) Open(title string, options []string, current int) bool {
	if len(options) == 0 {
		return false
	}
	if current < 0 || current >= len(options) {
		current = 0
	}
	s.title = title
	s.options = append([]string(nil), options...)
	s.index = current
	s.active = true
	return true
}

func (s *selectionDialog) Active() bool {
	return s.active
}

func (s *selectionDialog) Move(delta int) {
	if !s.active || len(s.options) == 0 {
		return
	}
	s.index += delta
	if s.index < 0 {
		s.index = 0
	}
	if s.index >= len(s.options) {
		s.index = len(s.options) - 1
	}
}

func (s *selectionDialog) Confirm() (choice string, ok bool) {
	if !s.active || len(s.options) == 0 {
		s.Close()
		return "", false
	}
	choice = s.options[s.index]
	s.Close()
	return choice, true
}

func (s *selectionDialog) Cancel() {
	s.Close()
}

func (s *selectionDialog) Close() {
	s.active = false
	s.title = ""
	s.options = nil
	s.index = 0
}

func (s *selectionDialog) Render(width, height int) string {
	if !s.active {
		return ""
	}

	optionStyle := lipgloss.NewStyle().
		Padding(0, 2).
		Margin(0, 1)

	selectedStyle := lipgloss.NewStyle().
		Padding(0, 2).
		Margin(0, 1).
		Background(lipgloss.Color("4")).
		Foreground(lipgloss.Color("0")).
		Bold(true)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		MarginBottom(1)

	var b strings.Builder
	b.WriteString(titleStyle.Render(s.title))
	b.WriteString("\n")

	for i, opt := range s.options {
		if i == s.index {
			b.WriteString(selectedStyle.Render("▸ " + opt))
		} else {
			b.WriteString(optionStyle.Render("  " + opt))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Faint(true).Render("↑/↓ navigate  Enter select  Esc cancel"))

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("4")).
		Padding(1, 2)

	content := modalStyle.Render(b.String())
	if width <= 0 || height <= 0 {
		return content
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
}

package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type page int

const (
	fingersPage page = iota
	keysPage
)

const (
	reloadEvery = 30 * time.Second
	barWidth    = 30
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true)
	activeTab   = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	inactiveTab = lipgloss.NewStyle().Faint(true).Padding(0, 1)
	barStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	faintStyle  = lipgloss.NewStyle().Faint(true)
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

type model struct {
	db     *sql.DB
	page   page
	stats  stats
	err    error
	offset int
	height int
}

type statsMsg struct {
	stats stats
	err   error
}

type tickMsg time.Time

func runViewer(db *sql.DB) error {
	_, err := tea.NewProgram(model{db: db}).Run()
	return err
}

func loadCmd(db *sql.DB) tea.Cmd {
	return func() tea.Msg {
		s, err := loadStats(db)
		return statsMsg{stats: s, err: err}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(reloadEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadCmd(m.db), tickCmd())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case statsMsg:
		m.stats, m.err = msg.stats, msg.err
	case tickMsg:
		return m, tea.Batch(loadCmd(m.db), tickCmd())
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "tab", "left", "right", "h", "l":
			m.page = 1 - m.page
			m.offset = 0
		case "1":
			m.page, m.offset = fingersPage, 0
		case "2":
			m.page, m.offset = keysPage, 0
		case "j", "down":
			m.offset++
		case "k", "up":
			m.offset--
		case "r":
			return m, loadCmd(m.db)
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder

	tabs := []string{inactiveTab.Render("1 fingers"), inactiveTab.Render("2 keys")}
	tabs[m.page] = activeTab.Render([]string{"1 fingers", "2 keys"}[m.page])
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
	b.WriteString("  " + titleStyle.Render(fmt.Sprintf("%d presses", m.stats.total)))
	if m.stats.since != "" {
		b.WriteString(faintStyle.Render(" since " + m.stats.since))
	}
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(errStyle.Render("error: "+m.err.Error()) + "\n\n")
	}

	var lines []string
	if m.page == fingersPage {
		lines = m.fingerLines()
	} else {
		lines = m.keyLines()
	}

	// header (2) + footer (2) lines
	visible := max(m.height-4, 1)
	offset := min(max(m.offset, 0), max(len(lines)-visible, 0))
	end := min(offset+visible, len(lines))
	for _, line := range lines[offset:end] {
		b.WriteString(line + "\n")
	}

	b.WriteString("\n" + faintStyle.Render("tab switch · j/k scroll · r reload · q quit · saved by the recorder every 5 min"))

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m model) fingerLines() []string {
	most := m.stats.unmapped
	for _, f := range m.stats.fingers {
		most = max(most, f.presses)
	}

	var lines []string
	for _, f := range m.stats.fingers {
		lines = append(lines, m.row(fmt.Sprintf("%-13s", f.name), f.presses, most))
	}
	if m.stats.unmapped > 0 {
		lines = append(lines, m.row(fmt.Sprintf("%-13s", "unmapped"), m.stats.unmapped, most))
	}
	return lines
}

func (m model) keyLines() []string {
	if len(m.stats.keys) == 0 {
		return []string{faintStyle.Render("no presses saved yet")}
	}
	most := m.stats.keys[0].presses

	var lines []string
	for _, k := range m.stats.keys {
		label := fmt.Sprintf("%-15s %s", k.name, faintStyle.Render(fmt.Sprintf("%-13s", k.finger)))
		lines = append(lines, m.row(label, k.presses, most))
	}
	return lines
}

func (m model) row(label string, presses, most int) string {
	return fmt.Sprintf("%s %s %8d %5.1f%%", label, barStyle.Render(bar(presses, most, barWidth)), presses, percent(presses, m.stats.total))
}

func bar(n, most, width int) string {
	filled := 0
	if most > 0 {
		filled = n * width / most
	}
	return strings.Repeat("█", filled) + strings.Repeat(" ", width-filled)
}

func percent(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) * 100 / float64(total)
}

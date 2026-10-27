package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"scriptman/internal/registry"
	"scriptman/internal/runner"
)

type screen int

const (
	screenList screen = iota
	screenParams
	screenConfirm
	screenRunning
	screenResult
)

type model struct {
	scripts []registry.Script
	cursor  int
	state   screen

	current *registry.Script
	inputs  []textinput.Model
	focus   int

	output []string
	err    error

	stream *runner.Stream
}

type lineMsg string

type doneMsg struct{ err error }

// nextLine читает одну строку из канала; если канал закрыт — doneMsg
func nextLine(st *runner.Stream) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-st.Lines
		if !ok {
			return doneMsg{err: <-st.Done}
		}
		return lineMsg(line)
	}
}

func New(scripts []registry.Script) model {
	return model{scripts: scripts, state: screenList}
}

func (m model) Init() tea.Cmd {
	return nil
}

type runDoneMsg struct {
	output string
	err    error
}

func startScript(s registry.Script, values map[string]string) tea.Cmd {
	return func() tea.Msg {
		st, err := runner.RunStream(s, values)
		if err != nil {
			return doneMsg{err: err}
		}
		// запоминаем стрим через замыкание — вернём его в Update через спец. сообщение
		return streamStartedMsg{st: st}
	}
}

type streamStartedMsg struct{ st *runner.Stream }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case screenList:
			return m.updateList(msg)
		case screenParams:
			return m.updateParams(msg)
		case screenConfirm:
			return m.updateConfirm(msg)
		case screenRunning:
			// во время выполнения игнорируем всё, кроме Ctrl+C
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		case screenResult:
			// любая клавиша → назад в список
			m.state = screenList
			m.current = nil
			m.err = nil
		}
	case streamStartedMsg:
		m.stream = msg.st
		m.output = nil
		m.err = nil
		m.state = screenRunning
		return m, nextLine(m.stream)

	case lineMsg:
		if m.stream != nil {
			m.output = append(m.output, string(msg))
			return m, nextLine(m.stream)
		}

	case doneMsg:
		m.err = msg.err
		m.stream = nil
		m.state = screenResult
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.scripts)-1 {
			m.cursor++
		}
	case "enter":
		if len(m.scripts) == 0 {
			return m, nil
		}
		s := &m.scripts[m.cursor]
		m.current = s
		m.inputs = m.buildInputs(*s)
		m.focus = 0
		if len(m.inputs) == 0 {
			// нет параметров — сразу к подтверждению или запуску
			if s.Dangerous {
				m.state = screenConfirm
			} else {
				m.state = screenRunning
				return m, startScript(*s, map[string]string{})
			}
		} else {
			m.state = screenParams
			return m, textinput.Blink
		}
	}
	return m, nil
}

func (m *model) buildInputs(s registry.Script) []textinput.Model {
	var out []textinput.Model
	for _, p := range s.Params {
		ti := textinput.New()
		ti.Placeholder = p.Label
		ti.Prompt = p.Name + ": "
		ti.SetValue(p.Default)
		if p.Type == "password" {
			ti.EchoMode = textinput.EchoPassword
		}
		out = append(out, ti)
	}
	if len(out) > 0 {
		out[0].Focus()
	}
	return out
}

func (m model) updateParams(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = screenList
		m.current = nil
		return m, nil

	case "tab", "down":
		if len(m.inputs) > 0 {
			m.inputs[m.focus].Blur()
			m.focus = (m.focus + 1) % len(m.inputs)
			m.inputs[m.focus].Focus()
		}
		return m, textinput.Blink

	case "shift+tab", "up":
		if len(m.inputs) > 0 {
			m.inputs[m.focus].Blur()
			m.focus = (m.focus - 1 + len(m.inputs)) % len(m.inputs)
			m.inputs[m.focus].Focus()
		}
		return m, textinput.Blink

	case "enter":
		// Проверяем обязательные
		var missing []string
		for i, p := range m.current.Params {
			if p.Required && strings.TrimSpace(m.inputs[i].Value()) == "" {
				missing = append(missing, p.Name)
			}
		}
		if len(missing) > 0 {
			// Просто остаёмся, можно было показать ошибку — пока так
			return m, nil
		}
		if m.current.Dangerous {
			m.state = screenConfirm
			return m, nil
		}
		values := m.collectValues()
		m.state = screenRunning
		return m, startScript(*m.current, values)
	}

	var cmd tea.Cmd
	m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	return m, cmd
}

func (m model) collectValues() map[string]string {
	values := map[string]string{}
	for i, p := range m.current.Params {
		values[p.Name] = m.inputs[i].Value()
	}
	return values
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		values := m.collectValues()
		m.state = screenRunning
		return m, startScript(*m.current, values)
	case "n", "N", "esc", "q":
		m.state = screenList
		m.current = nil
		return m, nil
	}
	return m, nil
}

// --- View ---

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	categoryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

func (m model) View() string {
	switch m.state {
	case screenList:
		return m.viewList()
	case screenParams:
		return m.viewParams()
	case screenConfirm:
		return m.viewConfirm()
	case screenRunning:
		return m.viewRunning()
	case screenResult:
		return m.viewResult()
	}
	return ""
}

func (m model) viewList() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Менеджер скриптов") + "\n\n")

	currentCat := ""
	for i, s := range m.scripts {
		if s.Category != currentCat {
			if currentCat != "" {
				b.WriteString("\n")
			}
			b.WriteString(categoryStyle.Render("["+s.Category+"]") + "\n")
			currentCat = s.Category
		}
		cursor := "  "
		line := fmt.Sprintf("%-20s %s", s.ID, s.Name)
		if i == m.cursor {
			cursor = "> "
			line = selectedStyle.Render(line)
		}
		b.WriteString(cursor + line + "\n")
	}

	b.WriteString("\n" + helpStyle.Render("↑/↓ — выбор, Enter — открыть, q — выход"))
	return b.String()
}

func (m model) viewParams() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(m.current.Name) + "\n")
	if m.current.Description != "" {
		b.WriteString(helpStyle.Render(m.current.Description) + "\n")
	}
	b.WriteString("\n")

	for i := range m.inputs {
		b.WriteString(m.inputs[i].View() + "\n")
	}

	b.WriteString("\n" + helpStyle.Render("Tab/↑↓ — переключение, Enter — запустить, Esc — назад"))
	return b.String()
}

func (m model) viewConfirm() string {
	return titleStyle.Render("ОПАСНАЯ ОПЕРАЦИЯ") + "\n\n" +
		m.current.Name + "\n" +
		m.current.Description + "\n\n" +
		"Запустить? [y/N]"
}

func (m model) viewRunning() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Выполняется: "+m.current.Name) + "\n\n")
	b.WriteString(strings.Join(m.output, "\n"))
	b.WriteString("\n\n" + helpStyle.Render("Ctrl+C — прервать (пока не реализовано)"))
	return b.String()
}

func (m model) viewResult() string {
	var b strings.Builder
	header := "Готово: " + m.current.Name
	if m.err != nil {
		header = errorStyle.Render("Ошибка: " + m.current.Name)
	}
	b.WriteString(titleStyle.Render(header) + "\n\n")
	b.WriteString(strings.Join(m.output, "\n"))
	if m.err != nil {
		b.WriteString("\n\n" + errorStyle.Render(m.err.Error()))
	}
	b.WriteString("\n\n" + helpStyle.Render("любая клавиша — назад"))
	return b.String()
}

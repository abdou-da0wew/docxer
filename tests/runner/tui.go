package runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	suites     []*SuiteGroup
	cursor     int
	state      ModelState
	executor   *Executor
	stats      TestRunStats
	width      int
	height     int
	help       help.Model
	keys       keyMap
	detailFile *TestFile
}

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Space    key.Binding
	Run      key.Binding
	RunAll   key.Binding
	Detail   key.Binding
	Unit     key.Binding
	Int      key.Binding
	Smoke    key.Binding
	Reality  key.Binding
	Quit     key.Binding
	Escape   key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Space, k.Run, k.RunAll, k.Detail, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Space},
		{k.Run, k.RunAll, k.Detail},
		{k.Unit, k.Int, k.Smoke, k.Reality},
		{k.Escape, k.Quit},
	}
}

func NewModel(projectRoot string) Model {
	suites := DefaultSuites()
	return Model{
		suites:   suites,
		state:    StateIdle,
		cursor:   0,
		executor: NewExecutor(projectRoot),
		stats:    TestRunStats{StartTime: time.Now()},
		help:     help.New(),
		keys: keyMap{
			Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("\u2191/k", "up")),
			Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("\u2193/j", "down")),
			Space:   key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "toggle file")),
			Run:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "run selected")),
			RunAll:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "run all")),
			Detail:  key.NewBinding(key.WithKeys("d", "enter"), key.WithHelp("d", "file detail")),
			Unit:    key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "toggle unit")),
			Int:     key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "toggle integration")),
			Smoke:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "toggle smoke")),
			Reality: key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "toggle reality")),
			Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
			Escape:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Escape):
			if m.state == StateDetail {
				m.state = StateIdle
				m.detailFile = nil
			}
		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 && m.state == StateIdle {
				m.cursor--
			}
		case key.Matches(msg, m.keys.Down):
			totalItems := m.totalFileCount()
			if m.cursor < totalItems-1 && m.state == StateIdle {
				m.cursor++
			}
		case key.Matches(msg, m.keys.Detail):
			if m.state == StateIdle {
				file := m.fileAtCursor()
				if file != nil {
					m.detailFile = file
					m.state = StateDetail
				}
			}
		case key.Matches(msg, m.keys.Run):
			if m.state == StateIdle {
				file := m.fileAtCursor()
				if file != nil {
					file.Running = true
					go m.executor.RunTestFile(file)
				}
			}
		case key.Matches(msg, m.keys.RunAll):
			if m.state == StateIdle {
				m.state = StateRunning
				m.stats = TestRunStats{StartTime: time.Now()}
				go func() {
					for _, suite := range m.suites {
						m.executor.RunSuite(suite)
					}
				}()
			}
		case key.Matches(msg, m.keys.Unit):
			m.toggleSuite(SuiteUnit)
		case key.Matches(msg, m.keys.Int):
			m.toggleSuite(SuiteIntegration)
		case key.Matches(msg, m.keys.Smoke):
			m.toggleSuite(SuiteSmoke)
		case key.Matches(msg, m.keys.Reality):
			m.toggleSuite(SuiteReality)
		}
	}

	return m, nil
}

func (m *Model) toggleSuite(suiteType SuiteType) {
	for _, s := range m.suites {
		if s.Type == suiteType {
			s.Finished = false
			s.Running = false
			s.Passed = 0
			s.Failed = 0
			for _, f := range s.Files {
				f.Finished = false
				f.Running = false
				f.Passed = 0
				f.Failed = 0
				f.Total = 0
				f.Tests = nil
			}
		}
	}
}

func (m Model) totalFileCount() int {
	count := 0
	for _, s := range m.suites {
		count += len(s.Files)
	}
	return count
}

func (m *Model) fileAtCursor() *TestFile {
	idx := 0
	for _, s := range m.suites {
		for _, f := range s.Files {
			if idx == m.cursor {
				return f
			}
			idx++
		}
	}
	return nil
}

func (m Model) View() string {
	if m.state == StateDetail {
		return m.detailView()
	}
	return m.mainView()
}

func (m Model) mainView() string {
	var b strings.Builder

	b.WriteString(StyleTitle.Render(fmt.Sprintf(" Docxer Test Runner v1.0  %s\n", time.Now().Format("15:04:05"))))
	b.WriteString(strings.Repeat("\u2500", m.width) + "\n")

	for _, suite := range m.suites {
		suiteLine := fmt.Sprintf(" [%s] %-15s (%d files)",
			suiteStatusIcon(suite),
			suite.Label,
			len(suite.Files),
		)
		if suite.Running {
			b.WriteString(StyleRunning.Render(suiteLine) + "\n")
		} else {
			b.WriteString(StyleInfo.Render(suiteLine) + "\n")
		}
	}

	b.WriteString(strings.Repeat("\u2500", m.width) + "\n")
	b.WriteString(StyleHeader.Render(" Files:\n"))

	idx := 0
	for _, suite := range m.suites {
		for _, file := range suite.Files {
			cursor := "  "
			if idx == m.cursor {
				cursor = "\u2192 "
			}

			status := " "
			if file.Running {
				status = string(StyleRunning.Render("\u25CF"))
			} else if file.Finished && file.Failed > 0 {
				status = string(StyleFailed.Render("\u2717"))
			} else if file.Finished {
				status = string(StylePassed.Render("\u2713"))
			}

			fileLine := fmt.Sprintf("%s%s %s/%s", cursor, status, suite.Label, file.Name)
			if file.Finished {
				fileLine += fmt.Sprintf("  %d/%d", file.Passed, file.Total)
			}
			b.WriteString(fileLine + "\n")
			idx++
		}
	}

	b.WriteString(strings.Repeat("\u2500", m.width) + "\n")

	elapsed := time.Since(m.stats.StartTime)
	if m.state == StateRunning {
		b.WriteString(StyleRunning.Render(fmt.Sprintf(" Running... (%s)", elapsed.Round(time.Second))) + "\n")
	} else if elapsed > time.Second {
		b.WriteString(StyleInfo.Render(fmt.Sprintf(" Last run: %s", elapsed.Round(time.Second))) + "\n")
	}

	b.WriteString(StyleHelp.Render(" [\u2191\u2193] nav  [r] run  [R] all  [d] detail  [u/i/s/e] toggle  [q] quit\n"))

	return b.String()
}

func (m Model) detailView() string {
	if m.detailFile == nil {
		m.state = StateIdle
		return m.mainView()
	}

	var b strings.Builder
	file := m.detailFile

	b.WriteString(StyleTitle.Render(fmt.Sprintf(" Detail: %s/%s\n", file.Type, file.Name)))
	b.WriteString(strings.Repeat("\u2500", m.width) + "\n")
	b.WriteString(fmt.Sprintf(" Package: %s\n", file.Package))
	b.WriteString(fmt.Sprintf(" Path:    %s\n", file.Path))

	if len(file.Tags) > 0 {
		b.WriteString(fmt.Sprintf(" Tags:    %s\n", strings.Join(file.Tags, ", ")))
	}

	b.WriteString(fmt.Sprintf(" Results: %d passed, %d failed, %d total\n", file.Passed, file.Failed, file.Total))

	if len(file.Tests) > 0 {
		b.WriteString(strings.Repeat("\u2500", m.width) + "\n")
		b.WriteString(" Tests:\n")
		for _, test := range file.Tests {
			icon := CheckMark(test.Passed)
			if test.Passed {
				b.WriteString(StylePassed.Render(fmt.Sprintf("  %s %s", icon, test.Name)) + "\n")
			} else {
				errMsg := test.Error
				if errMsg == "" {
					errMsg = "failed"
				}
				b.WriteString(StyleFailed.Render(fmt.Sprintf("  %s %s", icon, test.Name)) + "\n")
				b.WriteString(StyleInfo.Render(fmt.Sprintf("     %s\n", errMsg)))
			}
		}
	}

	b.WriteString(strings.Repeat("\u2500", m.width) + "\n")
	b.WriteString(StyleHelp.Render(" [esc] back  [q] quit\n"))

	return b.String()
}

func suiteStatusIcon(suite *SuiteGroup) string {
	if suite.Running {
		return string(StyleRunning.Render("\u25CF"))
	}
	if suite.Finished {
		if suite.Failed > 0 {
			return string(StyleFailed.Render("\u2717"))
		}
		if suite.Passed > 0 {
			return string(StylePassed.Render("\u2713"))
		}
	}
	return string(StylePending.Render(" "))
}

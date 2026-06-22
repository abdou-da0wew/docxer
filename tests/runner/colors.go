package runner

import "github.com/charmbracelet/lipgloss"

var (
	StyleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C3AED"))
	StyleHeader   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF"))
	StylePassed   = lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981"))
	StyleFailed   = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444"))
	StyleRunning  = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B"))
	StylePending  = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	StyleInfo     = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))
	StyleSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#60A5FA"))
	StyleHelp     = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Italic(true)
	StyleProgress = lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981"))
)

func ColorForType(suiteType SuiteType) string {
	switch suiteType {
	case SuiteUnit:
		return "green"
	case SuiteIntegration:
		return "cyan"
	case SuiteSmoke:
		return "yellow"
	case SuiteReality:
		return "red"
	case SuiteLint:
		return "purple"
	default:
		return "white"
	}
}

func CheckMark(passed bool) string {
	if passed {
		return "\u2713"
	}
	return "\u2717"
}

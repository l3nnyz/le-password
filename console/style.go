package console

import (
	"strconv"

	"github.com/charmbracelet/lipgloss"
)

var (
	Accent = lipgloss.Color("#7D56F4")

	CountStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(Accent).
			Padding(0, 1)

	LabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C9C9C9")).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(0, 1)

	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Accent).
			Padding(0, 2)

	BulletStyle   = lipgloss.NewStyle().Foreground(Accent)
	PasswordStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#04B575"))
)

func Header(count int, participle, suffix string) string {
	return CountStyle.Render(strconv.Itoa(count)) + LabelStyle.Render(PasswordLabel(count, participle)+suffix)
}

func PasswordLabel(count int, participle string) string {
	if count > 1 {
		return "mots de passe " + participle + "s"
	}
	return "mot de passe " + participle
}

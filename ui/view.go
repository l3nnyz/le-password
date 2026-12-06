package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"le-password/console"
)

const (
	markerWidth     = 2
	labelWidth      = 25
	valueWidth      = 24
	columnWidth     = markerWidth + labelWidth + valueWidth
	columnGap       = 6
	twoColumnWidth  = 2*columnWidth + columnGap
	boxFrameWidth   = 6
	chromeLines     = 9
	minPreviewLines = 3
	minFormLines    = 3
	defaultUIWidth  = 120
	defaultUIHeight = 30
)

var (
	sectionStyle      = lipgloss.NewStyle().Bold(true).Foreground(console.Accent)
	fieldLabelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#C9C9C9"))
	focusedLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA"))
	plainValueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FAFAFA"))
	focusedValueStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#B9A6FF"))
	mutedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C6C6C"))
	flagStyle         = lipgloss.NewStyle().Foreground(console.Accent)
	toggleOnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F87"))
	warningStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFAF00"))
	successStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
	shortcutKeyStyle  = lipgloss.NewStyle().Bold(true).Foreground(console.Accent)
)

type shortcut struct {
	keys   string
	action string
}

var shortcuts = []shortcut{
	{"↑↓", "champ"},
	{"←→", "modifier"},
	{"espace", "cocher"},
	{"ctrl+r", "générer"},
	{"ctrl+c", "copier"},
	{"ctrl+s", "exporter"},
	{"échap", "quitter"},
}

func (f *passwordForm) View() string {
	layoutWidth := columnWidth
	wide := f.width >= twoColumnWidth
	if wide {
		layoutWidth = twoColumnWidth
	}
	formLines, focusLine := f.formLines(wide)
	previewLines := f.previewLineCount(len(formLines))
	formLines = cropAround(formLines, focusLine, max(minFormLines, f.height-chromeLines-previewLines))
	screen := []string{
		f.titleLine(),
		"",
		f.previewHeader(),
		f.previewBox(layoutWidth, previewLines),
		"",
		strings.Join(formLines, "\n"),
		"",
		f.hintLine(),
		footerLine(f.width),
	}
	return strings.Join(screen, "\n")
}

func (f *passwordForm) titleLine() string {
	return console.CountStyle.Render("le-password") + console.LabelStyle.Render("générateur de mots de passe · BCryptGenRandom")
}

func (f *passwordForm) previewHeader() string {
	if f.generationErr != nil {
		return errorStyle.Bold(true).Render("options invalides")
	}
	if len(f.passwords) == 0 {
		return console.LabelStyle.Render("aucun mot de passe")
	}
	return console.Header(len(f.passwords), "généré", "")
}

func (f *passwordForm) previewLineCount(formHeight int) int {
	wanted := max(1, len(f.passwords))
	available := f.height - chromeLines - formHeight
	return min(wanted, max(available, minPreviewLines))
}

func (f *passwordForm) previewBox(width, lineCount int) string {
	innerWidth := width - boxFrameWidth
	var rows []string
	if f.generationErr != nil {
		rows = append(rows, errorStyle.Render(ansi.Truncate(f.generationErr.Error(), innerWidth, "…")))
	} else if len(f.passwords) == 0 {
		rows = append(rows, mutedStyle.Render("Appuyez sur ")+shortcutKeyStyle.Render("ctrl+r")+mutedStyle.Render(" pour générer"))
	} else {
		shown := f.passwords
		if len(shown) > lineCount {
			shown = shown[:lineCount-1]
		}
		for _, password := range shown {
			rows = append(rows, console.BulletStyle.Render("› ")+console.PasswordStyle.Render(ansi.Truncate(password, innerWidth-2, "…")))
		}
		if hidden := len(f.passwords) - len(shown); hidden > 0 {
			overflow := fmt.Sprintf("… et %d autres, ctrl+c ou ctrl+s pour tous les récupérer", hidden)
			rows = append(rows, mutedStyle.Render(ansi.Truncate(overflow, innerWidth, "…")))
		}
	}
	return console.BoxStyle.Width(width - 2).Render(strings.Join(rows, "\n"))
}

func (f *passwordForm) formLines(wide bool) ([]string, int) {
	var columnLines [][]string
	focusColumn := 0
	focusLine := 0
	fieldIndex := 0
	for columnIndex, column := range f.columns {
		var lines []string
		for sectionIndex, section := range column {
			if sectionIndex > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, sectionStyle.Render(section.title))
			for _, field := range section.fields {
				if fieldIndex == f.focus {
					focusColumn = columnIndex
					focusLine = len(lines)
				}
				lines = append(lines, f.renderField(field, fieldIndex == f.focus))
				fieldIndex++
			}
		}
		columnLines = append(columnLines, lines)
	}
	left := columnLines[0]
	right := columnLines[1]
	if !wide {
		if focusColumn == 1 {
			focusLine += len(left) + 1
		}
		stacked := append(append(left, ""), right...)
		return stacked, focusLine
	}
	merged := make([]string, max(len(left), len(right)))
	for i := range merged {
		merged[i] = padRight(lineAt(left, i), columnWidth) + strings.Repeat(" ", columnGap) + lineAt(right, i)
	}
	return merged, focusLine
}

func lineAt(lines []string, index int) string {
	if index < len(lines) {
		return lines[index]
	}
	return ""
}

func padRight(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
}

func cropAround(lines []string, focusLine, rowCount int) []string {
	if rowCount >= len(lines) {
		return lines
	}
	start := min(max(focusLine-rowCount/2, 0), len(lines)-rowCount)
	return lines[start : start+rowCount]
}

func (f *passwordForm) renderField(field *formField, focused bool) string {
	marker := "  "
	if focused {
		marker = console.BulletStyle.Render("› ")
	}
	label := padRight(field.label, labelWidth)
	value := renderFieldValue(field, focused)
	if field.isLocked() {
		return marker + mutedStyle.Render(label+ansi.Strip(value))
	}
	if focused {
		return marker + focusedLabelStyle.Render(label) + value
	}
	return marker + fieldLabelStyle.Render(label) + value
}

func renderFieldValue(field *formField, focused bool) string {
	switch field.kind {
	case toggleField:
		if *field.checked {
			return toggleOnStyle.Render("● oui")
		}
		return mutedStyle.Render("○ non")
	case numberField:
		return renderAdjustable(strconv.Itoa(*field.number), focused)
	case choiceField:
		return renderAdjustable(field.choices[*field.selected], focused)
	}
	return renderText(*field.text, field.placeholder(), focused)
}

func renderAdjustable(shown string, focused bool) string {
	if focused {
		return focusedValueStyle.Render("‹ " + shown + " ›")
	}
	return plainValueStyle.Render(shown)
}

func renderText(text, placeholder string, focused bool) string {
	if !focused {
		if text == "" {
			return mutedStyle.Render(ansi.Truncate(placeholder, valueWidth, "…"))
		}
		return plainValueStyle.Render(ansi.Truncate(text, valueWidth, "…"))
	}
	cursor := focusedValueStyle.Render("│")
	if text == "" {
		return cursor + mutedStyle.Render(ansi.Truncate(placeholder, valueWidth-1, "…"))
	}
	typed := []rune(text)
	if len(typed) > valueWidth-1 {
		typed = typed[len(typed)-(valueWidth-1):]
	}
	return focusedValueStyle.Render(string(typed)) + cursor
}

func (f *passwordForm) hintLine() string {
	if f.notice.text != "" {
		return ansi.Truncate(f.notice.style.Render(f.notice.text), f.width, "…")
	}
	field := f.fields[f.focus]
	return ansi.Truncate(mutedStyle.Render(field.hint)+"  "+flagStyle.Render(field.flagNames), f.width, "…")
}

func footerLine(width int) string {
	parts := make([]string, len(shortcuts))
	for i, entry := range shortcuts {
		parts[i] = shortcutKeyStyle.Render(entry.keys) + " " + mutedStyle.Render(entry.action)
	}
	return ansi.Truncate(strings.Join(parts, mutedStyle.Render(" · ")), width, "…")
}

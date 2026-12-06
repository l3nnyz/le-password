package ui

import (
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

const maxTextLength = 256

type fieldKind int

const (
	toggleField fieldKind = iota
	numberField
	choiceField
	textField
)

type formField struct {
	label       string
	flagNames   string
	hint        string
	kind        fieldKind
	checked     *bool
	number      *int
	minimum     int
	maximum     int
	selected    *int
	choices     []string
	text        *string
	placeholder func() string
	locked      func() bool
}

func (field *formField) isLocked() bool {
	return field.locked != nil && field.locked()
}

func fixedPlaceholder(text string) func() string {
	return func() string { return text }
}

type formSection struct {
	title  string
	fields []*formField
}

func editToggle(field *formField, key tea.KeyMsg) bool {
	switch key.String() {
	case " ", "enter", "left", "right":
		*field.checked = !*field.checked
		return true
	}
	return false
}

func (f *passwordForm) editNumber(field *formField, key tea.KeyMsg) bool {
	switch key.String() {
	case "left", "-":
		return stepNumber(field, -1)
	case "right", "+":
		return stepNumber(field, 1)
	case "pgdown":
		return stepNumber(field, -10)
	case "pgup":
		return stepNumber(field, 10)
	case "backspace":
		f.replaceNumber = false
		*field.number /= 10
		return true
	}
	digit, isDigit := typedDigit(key)
	if !isDigit {
		return false
	}
	typed := *field.number*10 + digit
	if f.replaceNumber {
		typed = digit
	}
	f.replaceNumber = false
	*field.number = min(typed, field.maximum)
	return true
}

func stepNumber(field *formField, step int) bool {
	*field.number = min(max(*field.number+step, field.minimum), field.maximum)
	return true
}

func typedDigit(key tea.KeyMsg) (int, bool) {
	if key.Type != tea.KeyRunes || len(key.Runes) != 1 {
		return 0, false
	}
	char := key.Runes[0]
	if char < '0' || char > '9' {
		return 0, false
	}
	return int(char - '0'), true
}

func editChoice(field *formField, key tea.KeyMsg) bool {
	switch key.String() {
	case "left":
		*field.selected = (*field.selected - 1 + len(field.choices)) % len(field.choices)
		return true
	case "right", " ", "enter":
		*field.selected = (*field.selected + 1) % len(field.choices)
		return true
	}
	return false
}

func editText(field *formField, key tea.KeyMsg) bool {
	switch key.Type {
	case tea.KeyBackspace:
		typed := []rune(*field.text)
		if len(typed) == 0 {
			return false
		}
		*field.text = string(typed[:len(typed)-1])
		return true
	case tea.KeyCtrlU:
		cleared := *field.text != ""
		*field.text = ""
		return cleared
	case tea.KeySpace:
		return appendText(field, []rune{' '})
	case tea.KeyRunes:
		return appendText(field, key.Runes)
	}
	return false
}

func appendText(field *formField, typed []rune) bool {
	current := []rune(*field.text)
	before := len(current)
	for _, char := range typed {
		if unicode.IsControl(char) || len(current) >= maxTextLength {
			continue
		}
		current = append(current, char)
	}
	*field.text = string(current)
	return len(current) != before
}

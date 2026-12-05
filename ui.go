package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	alphabetStandard = iota
	alphabetDigits
	alphabetHex
	alphabetBase32
	alphabetBase64
)

const (
	exportText = iota
	exportJSON
	exportCSV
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
	maxTextLength   = 256
	defaultUIWidth  = 120
	defaultUIHeight = 30
)

var (
	sectionStyle      = lipgloss.NewStyle().Bold(true).Foreground(accent)
	fieldLabelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#C9C9C9"))
	focusedLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA"))
	plainValueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FAFAFA"))
	focusedValueStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#B9A6FF"))
	mutedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C6C6C"))
	flagStyle         = lipgloss.NewStyle().Foreground(accent)
	toggleOnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F87"))
	warningStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFAF00"))
	successStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
	shortcutKeyStyle  = lipgloss.NewStyle().Bold(true).Foreground(accent)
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

type formState struct {
	length        int
	count         int
	alphabet      int
	lower         bool
	upper         bool
	digits        bool
	symbols       bool
	customSymbols string
	noAmbiguous   bool
	exclude       string
	minLower      int
	minUpper      int
	minDigits     int
	minSymbols    int
	startLetter   bool
	noRepeat      bool
	groupSize     int
	separator     string
	prefix        string
	suffix        string
	exportFormat  int
	exportPath    string
	force         bool
}

func formStateFrom(opts options) formState {
	state := formState{
		length:        opts.length,
		count:         opts.count,
		lower:         !opts.noLower,
		upper:         !opts.noUpper,
		digits:        !opts.noDigits,
		symbols:       !opts.noSymbols,
		customSymbols: opts.symbols,
		noAmbiguous:   opts.noAmbiguous,
		exclude:       opts.exclude,
		minLower:      opts.minLower,
		minUpper:      opts.minUpper,
		minDigits:     opts.minDigits,
		minSymbols:    opts.minSymbols,
		startLetter:   opts.startLetter,
		noRepeat:      opts.noRepeat,
		groupSize:     opts.groupSize,
		separator:     opts.separator,
		prefix:        opts.prefix,
		suffix:        opts.suffix,
		exportPath:    opts.exportPath,
		force:         opts.force,
	}
	switch {
	case opts.digitsOnly:
		state.alphabet = alphabetDigits
	case opts.hex:
		state.alphabet = alphabetHex
	case opts.base32:
		state.alphabet = alphabetBase32
	case opts.base64:
		state.alphabet = alphabetBase64
	}
	switch {
	case opts.json:
		state.exportFormat = exportJSON
	case opts.csv:
		state.exportFormat = exportCSV
	}
	return state
}

func (s formState) toOptions() options {
	opts := options{
		length:      s.length,
		count:       s.count,
		noAmbiguous: s.noAmbiguous,
		exclude:     s.exclude,
		startLetter: s.startLetter,
		noRepeat:    s.noRepeat,
		groupSize:   s.groupSize,
		separator:   defaultSeparator,
		prefix:      s.prefix,
		suffix:      s.suffix,
		json:        s.exportFormat == exportJSON,
		csv:         s.exportFormat == exportCSV,
		exportPath:  s.exportPath,
		force:       s.force,
	}
	if s.groupSize > 0 {
		opts.separator = s.separator
	}
	switch s.alphabet {
	case alphabetDigits:
		opts.digitsOnly = true
		opts.minDigits = s.minDigits
	case alphabetHex:
		opts.hex = true
	case alphabetBase32:
		opts.base32 = true
	case alphabetBase64:
		opts.base64 = true
	default:
		s.applyCharacterClasses(&opts)
	}
	return opts
}

func (s formState) applyCharacterClasses(opts *options) {
	opts.noLower = !s.lower
	opts.noUpper = !s.upper
	opts.noDigits = !s.digits
	opts.noSymbols = !s.symbols
	if s.lower {
		opts.minLower = s.minLower
	}
	if s.upper {
		opts.minUpper = s.minUpper
	}
	if s.digits {
		opts.minDigits = s.minDigits
	}
	if s.symbols {
		opts.symbols = s.customSymbols
		opts.minSymbols = s.minSymbols
	}
}

func (s *formState) classesLocked() bool {
	return s.alphabet != alphabetStandard
}

func (s *formState) lowerLocked() bool {
	return s.classesLocked() || !s.lower
}

func (s *formState) upperLocked() bool {
	return s.classesLocked() || !s.upper
}

func (s *formState) digitsLocked() bool {
	if s.alphabet == alphabetDigits {
		return false
	}
	return s.classesLocked() || !s.digits
}

func (s *formState) symbolsLocked() bool {
	return s.classesLocked() || !s.symbols
}

func (s *formState) separatorLocked() bool {
	return s.groupSize == 0
}

func (s *formState) defaultExportPath() string {
	switch s.exportFormat {
	case exportJSON:
		return "mots-de-passe.json"
	case exportCSV:
		return "mots-de-passe.csv"
	}
	return "mots-de-passe.txt"
}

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

type notice struct {
	text  string
	style lipgloss.Style
}

type passwordForm struct {
	state         formState
	columns       [][]formSection
	fields        []*formField
	focus         int
	replaceNumber bool
	passwords     []string
	generationErr error
	notice        notice
	pendingExport string
	width         int
	height        int
}

func openUI(opts options) error {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return errors.New("-openui nécessite une console interactive")
	}
	_, err := tea.NewProgram(newPasswordForm(formStateFrom(opts)), tea.WithAltScreen()).Run()
	return err
}

func hasOwnConsole() bool {
	processIDs := make([]uint32, 2)
	attached, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&processIDs[0])), uintptr(len(processIDs)))
	return attached == 1
}

func newPasswordForm(state formState) *passwordForm {
	form := &passwordForm{state: state, width: defaultUIWidth, height: defaultUIHeight, replaceNumber: true}
	s := &form.state
	form.columns = [][]formSection{
		{
			{"Longueur et quantité", []*formField{
				{label: "Longueur", flagNames: "-l", hint: "Nombre de caractères de chaque mot de passe (4 à 1024)", kind: numberField, number: &s.length, minimum: 1, maximum: maxLength},
				{label: "Nombre", flagNames: "-n", hint: "Mots de passe générés à la fois", kind: numberField, number: &s.count, minimum: 1, maximum: maxExportCount},
			}},
			{"Jeu de caractères", []*formField{
				{label: "Alphabet", flagNames: "-digits -hex -base32 -base64", hint: "Jeu standard, chiffres seuls (code PIN) ou alphabet d'encodage", kind: choiceField, selected: &s.alphabet, choices: []string{"Standard", "Chiffres (PIN)", "Hexadécimal", "Base32", "Base64"}},
				{label: "Minuscules", flagNames: "-no-lower", hint: "Lettres de a à z", kind: toggleField, checked: &s.lower, locked: s.classesLocked},
				{label: "Majuscules", flagNames: "-no-upper", hint: "Lettres de A à Z", kind: toggleField, checked: &s.upper, locked: s.classesLocked},
				{label: "Chiffres", flagNames: "-no-digits", hint: "Chiffres de 0 à 9", kind: toggleField, checked: &s.digits, locked: s.classesLocked},
				{label: "Symboles", flagNames: "-no-symbols", hint: "Symboles ASCII, ceux par défaut ou les vôtres", kind: toggleField, checked: &s.symbols, locked: s.classesLocked},
				{label: "Symboles personnalisés", flagNames: "-symbols", hint: "Remplacent les symboles par défaut (symboles ASCII uniquement)", kind: textField, text: &s.customSymbols, placeholder: fixedPlaceholder(defaultSymbols), locked: s.symbolsLocked},
				{label: "Sans caractères ambigus", flagNames: "-no-ambiguous", hint: "Exclut les caractères faciles à confondre : " + ambiguousChars, kind: toggleField, checked: &s.noAmbiguous},
				{label: "Caractères exclus", flagNames: "-exclude", hint: "Caractères retirés de tous les mots de passe", kind: textField, text: &s.exclude, placeholder: fixedPlaceholder("aucun")},
			}},
		},
		{
			{"Règles de génération", []*formField{
				{label: "Minuscules minimum", flagNames: "-min-lower", hint: "Nombre minimum de minuscules (0 : au moins une)", kind: numberField, number: &s.minLower, maximum: maxLength, locked: s.lowerLocked},
				{label: "Majuscules minimum", flagNames: "-min-upper", hint: "Nombre minimum de majuscules (0 : au moins une)", kind: numberField, number: &s.minUpper, maximum: maxLength, locked: s.upperLocked},
				{label: "Chiffres minimum", flagNames: "-min-digits", hint: "Nombre minimum de chiffres (0 : au moins un)", kind: numberField, number: &s.minDigits, maximum: maxLength, locked: s.digitsLocked},
				{label: "Symboles minimum", flagNames: "-min-symbols", hint: "Nombre minimum de symboles (0 : au moins un)", kind: numberField, number: &s.minSymbols, maximum: maxLength, locked: s.symbolsLocked},
				{label: "Commence par une lettre", flagNames: "-start-letter", hint: "Le premier caractère est toujours une lettre", kind: toggleField, checked: &s.startLetter},
				{label: "Sans répétition", flagNames: "-no-repeat", hint: "Interdit deux caractères identiques consécutifs", kind: toggleField, checked: &s.noRepeat},
			}},
			{"Mise en forme", []*formField{
				{label: "Groupes de", flagNames: "-group", hint: "Sépare le mot de passe en groupes de n caractères (0 : désactivé)", kind: numberField, number: &s.groupSize, maximum: maxLength},
				{label: "Séparateur", flagNames: "-sep", hint: "Texte placé entre les groupes", kind: textField, text: &s.separator, placeholder: fixedPlaceholder("obligatoire"), locked: s.separatorLocked},
				{label: "Préfixe", flagNames: "-prefix", hint: "Texte ajouté au début de chaque mot de passe", kind: textField, text: &s.prefix, placeholder: fixedPlaceholder("aucun")},
				{label: "Suffixe", flagNames: "-suffix", hint: "Texte ajouté à la fin de chaque mot de passe", kind: textField, text: &s.suffix, placeholder: fixedPlaceholder("aucun")},
			}},
			{"Export", []*formField{
				{label: "Format", flagNames: "-json -csv", hint: "Format du fichier écrit avec ctrl+s", kind: choiceField, selected: &s.exportFormat, choices: []string{"Texte", "JSON", "CSV"}},
				{label: "Fichier", flagNames: "-export", hint: "Chemin du fichier écrit avec ctrl+s", kind: textField, text: &s.exportPath, placeholder: s.defaultExportPath},
				{label: "Écraser sans demander", flagNames: "-force", hint: "Remplace le fichier s'il existe déjà, sans confirmation", kind: toggleField, checked: &s.force},
			}},
		},
	}
	for _, column := range form.columns {
		for _, section := range column {
			form.fields = append(form.fields, section.fields...)
		}
	}
	return form
}

func (f *passwordForm) Init() tea.Cmd {
	return nil
}

func (f *passwordForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.width = msg.Width
		f.height = msg.Height
	case tea.KeyMsg:
		return f, f.pressKey(msg)
	}
	return f, nil
}

func (f *passwordForm) pressKey(key tea.KeyMsg) tea.Cmd {
	if f.pendingExport != "" {
		f.answerOverwrite(key)
		return nil
	}
	switch key.String() {
	case "esc", "ctrl+q":
		return tea.Quit
	case "ctrl+r":
		f.notice = notice{}
		f.generate()
	case "ctrl+c":
		f.copyPasswords()
	case "ctrl+s":
		f.exportPasswords()
	case "up", "shift+tab":
		f.moveFocus(-1)
	case "down", "tab":
		f.moveFocus(1)
	default:
		f.editFocusedField(key)
	}
	return nil
}

func (f *passwordForm) moveFocus(direction int) {
	next := f.focus
	for range f.fields {
		next = (next + direction + len(f.fields)) % len(f.fields)
		if !f.fields[next].isLocked() {
			f.focus = next
			f.replaceNumber = true
			f.notice = notice{}
			return
		}
	}
}

func (f *passwordForm) editFocusedField(key tea.KeyMsg) {
	field := f.fields[f.focus]
	changed := false
	switch field.kind {
	case toggleField:
		changed = editToggle(field, key)
	case numberField:
		changed = f.editNumber(field, key)
	case choiceField:
		changed = editChoice(field, key)
	case textField:
		changed = editText(field, key)
	}
	if changed {
		f.notice = notice{}
	}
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

func (f *passwordForm) generate() {
	opts := f.state.toOptions()
	chars, err := buildCharset(opts)
	if err == nil {
		f.passwords, err = formattedPasswords(opts, chars)
	}
	f.generationErr = err
	if err != nil {
		f.passwords = nil
	}
}

func (f *passwordForm) copyPasswords() {
	if len(f.passwords) == 0 {
		f.notice = notice{"aucun mot de passe à copier", errorStyle}
		return
	}
	if err := copyToClipboard(strings.Join(f.passwords, "\r\n")); err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	copied := strconv.Itoa(len(f.passwords)) + " " + passwordLabel(len(f.passwords), "copié")
	f.notice = notice{copied + " dans le presse-papier, hors historique Windows", successStyle}
}

func (f *passwordForm) exportPasswords() {
	if len(f.passwords) == 0 {
		f.notice = notice{"aucun mot de passe à exporter", errorStyle}
		return
	}
	path := f.state.exportPath
	if path == "" {
		path = f.state.defaultExportPath()
	}
	if _, err := os.Stat(path); err == nil && !f.state.force {
		f.pendingExport = path
		f.notice = notice{path + " existe déjà. L'écraser ? [o/N]", warningStyle}
		return
	}
	f.writeExport(path)
}

func (f *passwordForm) answerOverwrite(key tea.KeyMsg) {
	path := f.pendingExport
	f.pendingExport = ""
	switch key.String() {
	case "o", "O", "y", "Y":
		f.writeExport(path)
		return
	}
	f.notice = notice{"export annulé : " + path + " n'a pas été modifié", mutedStyle}
}

func (f *passwordForm) writeExport(path string) {
	document := renderExport(f.state.toOptions(), f.passwords)
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	exported := strconv.Itoa(len(f.passwords)) + " " + passwordLabel(len(f.passwords), "exporté")
	f.notice = notice{exported + " vers " + absolutePath, successStyle}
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
	return countStyle.Render("le-password") + labelStyle.Render("générateur de mots de passe · BCryptGenRandom")
}

func (f *passwordForm) previewHeader() string {
	if f.generationErr != nil {
		return errorStyle.Bold(true).Render("options invalides")
	}
	if len(f.passwords) == 0 {
		return labelStyle.Render("aucun mot de passe")
	}
	return header(len(f.passwords), "généré", "")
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
			rows = append(rows, bulletStyle.Render("› ")+passwordStyle.Render(ansi.Truncate(password, innerWidth-2, "…")))
		}
		if hidden := len(f.passwords) - len(shown); hidden > 0 {
			overflow := fmt.Sprintf("… et %d autres, ctrl+c ou ctrl+s pour tous les récupérer", hidden)
			rows = append(rows, mutedStyle.Render(ansi.Truncate(overflow, innerWidth, "…")))
		}
	}
	return boxStyle.Width(width - 2).Render(strings.Join(rows, "\n"))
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
		marker = bulletStyle.Render("› ")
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

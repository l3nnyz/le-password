package ui

import (
	"errors"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"le-password/config"
	"le-password/console"
	"le-password/password"
)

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

func Open(opts config.Options) error {
	if !console.IsTerminal(os.Stdin) || !console.IsTerminal(os.Stdout) {
		return errors.New("-openui nécessite une console interactive")
	}
	_, err := tea.NewProgram(newPasswordForm(formStateFrom(opts)), tea.WithAltScreen()).Run()
	return err
}

func newPasswordForm(state formState) *passwordForm {
	form := &passwordForm{state: state, width: defaultUIWidth, height: defaultUIHeight, replaceNumber: true}
	s := &form.state
	form.columns = [][]formSection{
		{
			{"Longueur et quantité", []*formField{
				{label: "Longueur", flagNames: "-l", hint: "Nombre de caractères de chaque mot de passe (4 à 1024)", kind: numberField, number: &s.length, minimum: 1, maximum: config.MaxLength},
				{label: "Nombre", flagNames: "-n", hint: "Mots de passe générés à la fois", kind: numberField, number: &s.count, minimum: 1, maximum: config.MaxExportCount},
			}},
			{"Jeu de caractères", []*formField{
				{label: "Alphabet", flagNames: "-digits -hex -base32 -base64", hint: "Jeu standard, chiffres seuls (code PIN) ou alphabet d'encodage", kind: choiceField, selected: &s.alphabet, choices: []string{"Standard", "Chiffres (PIN)", "Hexadécimal", "Base32", "Base64"}},
				{label: "Minuscules", flagNames: "-no-lower", hint: "Lettres de a à z", kind: toggleField, checked: &s.lower, locked: s.classesLocked},
				{label: "Majuscules", flagNames: "-no-upper", hint: "Lettres de A à Z", kind: toggleField, checked: &s.upper, locked: s.classesLocked},
				{label: "Chiffres", flagNames: "-no-digits", hint: "Chiffres de 0 à 9", kind: toggleField, checked: &s.digits, locked: s.classesLocked},
				{label: "Symboles", flagNames: "-no-symbols", hint: "Symboles ASCII, ceux par défaut ou les vôtres", kind: toggleField, checked: &s.symbols, locked: s.classesLocked},
				{label: "Symboles personnalisés", flagNames: "-symbols", hint: "Remplacent les symboles par défaut (symboles ASCII uniquement)", kind: textField, text: &s.customSymbols, placeholder: fixedPlaceholder(password.DefaultSymbols), locked: s.symbolsLocked},
				{label: "Sans caractères ambigus", flagNames: "-no-ambiguous", hint: "Exclut les caractères faciles à confondre : " + password.AmbiguousChars, kind: toggleField, checked: &s.noAmbiguous},
				{label: "Caractères exclus", flagNames: "-exclude", hint: "Caractères retirés de tous les mots de passe", kind: textField, text: &s.exclude, placeholder: fixedPlaceholder("aucun")},
			}},
		},
		{
			{"Règles de génération", []*formField{
				{label: "Minuscules minimum", flagNames: "-min-lower", hint: "Nombre minimum de minuscules (0 : au moins une)", kind: numberField, number: &s.minLower, maximum: config.MaxLength, locked: s.lowerLocked},
				{label: "Majuscules minimum", flagNames: "-min-upper", hint: "Nombre minimum de majuscules (0 : au moins une)", kind: numberField, number: &s.minUpper, maximum: config.MaxLength, locked: s.upperLocked},
				{label: "Chiffres minimum", flagNames: "-min-digits", hint: "Nombre minimum de chiffres (0 : au moins un)", kind: numberField, number: &s.minDigits, maximum: config.MaxLength, locked: s.digitsLocked},
				{label: "Symboles minimum", flagNames: "-min-symbols", hint: "Nombre minimum de symboles (0 : au moins un)", kind: numberField, number: &s.minSymbols, maximum: config.MaxLength, locked: s.symbolsLocked},
				{label: "Commence par une lettre", flagNames: "-start-letter", hint: "Le premier caractère est toujours une lettre", kind: toggleField, checked: &s.startLetter},
				{label: "Sans répétition", flagNames: "-no-repeat", hint: "Interdit deux caractères identiques consécutifs", kind: toggleField, checked: &s.noRepeat},
			}},
			{"Mise en forme", []*formField{
				{label: "Groupes de", flagNames: "-group", hint: "Sépare le mot de passe en groupes de n caractères (0 : désactivé)", kind: numberField, number: &s.groupSize, maximum: config.MaxLength},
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

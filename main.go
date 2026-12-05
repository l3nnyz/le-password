package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

var (
	accent = lipgloss.Color("#7D56F4")

	countStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(accent).
			Padding(0, 1)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C9C9C9")).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(0, 1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 2)

	bulletStyle   = lipgloss.NewStyle().Foreground(accent)
	passwordStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#04B575"))
)

const (
	defaultLength    = 16
	defaultCount     = 1
	defaultSeparator = "-"
	maxLength        = 1024
	maxConsoleCount  = 100
	maxExportCount   = 1000
)

type options struct {
	length      int
	count       int
	exportPath  string
	force       bool
	noSymbols   bool
	noLower     bool
	noUpper     bool
	noDigits    bool
	noAmbiguous bool
	symbols     string
	exclude     string
	minLower    int
	minUpper    int
	minDigits   int
	minSymbols  int
	clip        bool
	json        bool
	csv         bool
	digitsOnly  bool
	groupSize   int
	separator   string
	startLetter bool
	noRepeat    bool
	prefix      string
	suffix      string
	hex         bool
	base32      bool
	base64      bool
}

func main() {
	if err := run(parseOptions()); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}

func parseOptions() options {
	var opts options
	flag.Usage = printUsage
	flag.IntVar(&opts.length, "l", defaultLength, "`longueur` de chaque mot de passe, entre 4 et 1024")
	flag.IntVar(&opts.count, "n", defaultCount, "`nombre` de mots de passe à générer, jusqu'à 100 en console, 1000 avec -export")
	flag.StringVar(&opts.exportPath, "export", "", "écrit les mots de passe dans ce `fichier` au lieu de les afficher")
	flag.BoolVar(&opts.force, "force", false, "écrase le fichier d'export sans demander confirmation")
	flag.BoolVar(&opts.noSymbols, "no-symbols", false, "n'utilise aucun symbole")
	flag.BoolVar(&opts.noAmbiguous, "no-ambiguous", false, "exclut les caractères faciles à confondre ("+ambiguousChars+")")
	flag.StringVar(&opts.symbols, "symbols", "", "utilise ces `symboles` à la place de "+defaultSymbols+" (ASCII uniquement)")
	flag.BoolVar(&opts.noLower, "no-lower", false, "n'utilise aucune minuscule")
	flag.BoolVar(&opts.noUpper, "no-upper", false, "n'utilise aucune majuscule")
	flag.BoolVar(&opts.noDigits, "no-digits", false, "n'utilise aucun chiffre")
	flag.BoolVar(&opts.digitsOnly, "digits", false, "n'utilise que des chiffres, par exemple pour un code PIN")
	flag.StringVar(&opts.exclude, "exclude", "", "retire ces `caractères` de tous les mots de passe")
	flag.IntVar(&opts.minLower, "min-lower", 0, "impose au moins `n` minuscules")
	flag.IntVar(&opts.minUpper, "min-upper", 0, "impose au moins `n` majuscules")
	flag.IntVar(&opts.minDigits, "min-digits", 0, "impose au moins `n` chiffres")
	flag.IntVar(&opts.minSymbols, "min-symbols", 0, "impose au moins `n` symboles")
	flag.BoolVar(&opts.clip, "clip", false, "copie les mots de passe dans le presse-papier sans les afficher")
	flag.IntVar(&opts.groupSize, "group", 0, "sépare chaque mot de passe en groupes de `n` caractères")
	flag.StringVar(&opts.separator, "sep", defaultSeparator, "`texte` placé entre les groupes de -group")
	flag.BoolVar(&opts.json, "json", false, "écrit les mots de passe au format JSON")
	flag.BoolVar(&opts.csv, "csv", false, "écrit les mots de passe au format CSV (colonnes index,password)")
	flag.BoolVar(&opts.startLetter, "start-letter", false, "le premier caractère est toujours une lettre")
	flag.BoolVar(&opts.noRepeat, "no-repeat", false, "interdit deux caractères identiques consécutifs")
	flag.StringVar(&opts.prefix, "prefix", "", "ajoute ce `texte` au début de chaque mot de passe")
	flag.StringVar(&opts.suffix, "suffix", "", "ajoute ce `texte` à la fin de chaque mot de passe")
	flag.BoolVar(&opts.hex, "hex", false, "n'utilise que 0-9 et a-f")
	flag.BoolVar(&opts.base32, "base32", false, "n'utilise que A-Z et 2-7")
	flag.BoolVar(&opts.base64, "base64", false, "n'utilise que A-Z, a-z, 0-9, + et /")
	flag.Parse()
	return opts
}

func run(opts options) error {
	if err := checkOutputOptions(opts); err != nil {
		return err
	}
	chars, err := buildCharset(opts)
	if err != nil {
		return err
	}
	passwords, err := formattedPasswords(opts, chars)
	if err != nil {
		return err
	}
	if document, isStructured := structuredOutput(opts, passwords); isStructured {
		if opts.exportPath == "" {
			fmt.Print(document)
			return nil
		}
		return writeExport(opts.exportPath, opts.force, document, len(passwords))
	}
	if opts.clip {
		return clipPasswords(passwords)
	}
	if opts.exportPath == "" {
		printPasswords(passwords)
		return nil
	}
	return exportPasswords(opts.exportPath, opts.force, passwords)
}

func checkOutputOptions(opts options) error {
	if opts.clip && opts.exportPath != "" {
		return errors.New("-clip et -export ne peuvent pas être utilisés ensemble")
	}
	if opts.json && opts.csv {
		return errors.New("-json et -csv ne peuvent pas être utilisés ensemble")
	}
	if opts.clip && (opts.json || opts.csv) {
		return errors.New("-clip ne peut pas être utilisé avec -json ou -csv")
	}
	return checkCount(opts)
}

func formattedPasswords(opts options, chars charset) ([]string, error) {
	if opts.groupSize < 0 {
		return nil, errors.New("-group ne peut pas être négatif")
	}
	if opts.separator == "" {
		return nil, errors.New("-sep ne peut pas être vide")
	}
	if err := checkAffix("-prefix", opts.prefix); err != nil {
		return nil, err
	}
	if err := checkAffix("-suffix", opts.suffix); err != nil {
		return nil, err
	}
	if opts.length > maxLength {
		return nil, fmt.Errorf("la longueur doit être d'au plus %d", maxLength)
	}
	passwords, err := GenerateMany(chars, opts.length, opts.count)
	if err != nil {
		return nil, err
	}
	for i, password := range passwords {
		if opts.groupSize > 0 {
			password = groupPassword(password, opts.groupSize, opts.separator)
		}
		passwords[i] = opts.prefix + password + opts.suffix
	}
	return passwords, nil
}

func checkAffix(flagName, text string) error {
	for _, char := range text {
		if unicode.IsControl(char) {
			return fmt.Errorf("%s ne peut pas contenir de caractère de contrôle", flagName)
		}
	}
	return nil
}

func checkCount(opts options) error {
	if opts.exportPath != "" {
		if opts.count > maxExportCount {
			return fmt.Errorf("le nombre doit être d'au plus %d", maxExportCount)
		}
		return nil
	}
	if opts.count > maxConsoleCount {
		return fmt.Errorf("le nombre doit être d'au plus %d (jusqu'à %d avec -export)", maxConsoleCount, maxExportCount)
	}
	return nil
}

func buildCharset(opts options) (charset, error) {
	alphabet, err := selectAlphabet(opts)
	if err != nil {
		return charset{}, err
	}
	if alphabet != "" {
		chars := newCharset(charsetSpec{
			alphabet:    alphabet,
			noAmbiguous: opts.noAmbiguous,
			exclude:     opts.exclude,
			startLetter: opts.startLetter,
			noRepeat:    opts.noRepeat,
		})
		if err := chars.validate(); err != nil {
			return charset{}, err
		}
		return chars, nil
	}
	if opts.digitsOnly {
		if opts.noDigits {
			return charset{}, errors.New("-digits et -no-digits ne peuvent pas être utilisés ensemble")
		}
		if opts.symbols != "" {
			return charset{}, errors.New("-digits et -symbols ne peuvent pas être utilisés ensemble")
		}
		opts.noLower = true
		opts.noUpper = true
		opts.noSymbols = true
	}
	if opts.noSymbols && opts.symbols != "" {
		return charset{}, errors.New("-no-symbols et -symbols ne peuvent pas être utilisés ensemble")
	}
	symbols := defaultSymbols
	if opts.noSymbols {
		symbols = ""
	}
	if opts.symbols != "" {
		customSymbols, err := parseSymbols(opts.symbols)
		if err != nil {
			return charset{}, err
		}
		symbols = customSymbols
	}
	if err := checkMinimums(opts); err != nil {
		return charset{}, err
	}
	chars := newCharset(charsetSpec{
		symbols:     symbols,
		noLower:     opts.noLower,
		noUpper:     opts.noUpper,
		noDigits:    opts.noDigits,
		noAmbiguous: opts.noAmbiguous,
		exclude:     opts.exclude,
		minLower:    opts.minLower,
		minUpper:    opts.minUpper,
		minDigits:   opts.minDigits,
		minSymbols:  opts.minSymbols,
		startLetter: opts.startLetter,
		noRepeat:    opts.noRepeat,
	})
	if err := chars.validate(); err != nil {
		return charset{}, err
	}
	return chars, nil
}

func selectAlphabet(opts options) (string, error) {
	encodings := []struct {
		flagName string
		enabled  bool
		alphabet string
	}{
		{"-hex", opts.hex, hexAlphabet},
		{"-base32", opts.base32, base32Alphabet},
		{"-base64", opts.base64, base64Alphabet},
	}
	selected := ""
	selectedFlag := ""
	for _, encoding := range encodings {
		if !encoding.enabled {
			continue
		}
		if selected != "" {
			return "", fmt.Errorf("%s et %s ne peuvent pas être utilisés ensemble", selectedFlag, encoding.flagName)
		}
		selected = encoding.alphabet
		selectedFlag = encoding.flagName
	}
	if selected == "" {
		return "", nil
	}
	incompatibles := []struct {
		flagName string
		used     bool
	}{
		{"-digits", opts.digitsOnly},
		{"-symbols", opts.symbols != ""},
		{"-no-symbols", opts.noSymbols},
		{"-no-lower", opts.noLower},
		{"-no-upper", opts.noUpper},
		{"-no-digits", opts.noDigits},
		{"-min-lower", opts.minLower != 0},
		{"-min-upper", opts.minUpper != 0},
		{"-min-digits", opts.minDigits != 0},
		{"-min-symbols", opts.minSymbols != 0},
	}
	for _, incompatible := range incompatibles {
		if incompatible.used {
			return "", fmt.Errorf("%s et %s ne peuvent pas être utilisés ensemble", selectedFlag, incompatible.flagName)
		}
	}
	return selected, nil
}

func checkMinimums(opts options) error {
	minimums := []struct {
		flagName string
		minimum  int
		disabled bool
	}{
		{"-min-lower", opts.minLower, opts.noLower},
		{"-min-upper", opts.minUpper, opts.noUpper},
		{"-min-digits", opts.minDigits, opts.noDigits},
		{"-min-symbols", opts.minSymbols, opts.noSymbols},
	}
	for _, entry := range minimums {
		if entry.minimum < 0 {
			return fmt.Errorf("%s ne peut pas être négatif", entry.flagName)
		}
		if entry.minimum > 0 && entry.disabled {
			return fmt.Errorf("%s est incompatible avec la désactivation de cette catégorie", entry.flagName)
		}
	}
	return nil
}

func isTerminal(file *os.File) bool {
	return term.IsTerminal(file.Fd())
}

func header(count int, participle, suffix string) string {
	return countStyle.Render(strconv.Itoa(count)) + labelStyle.Render(passwordLabel(count, participle)+suffix)
}

func passwordLabel(count int, participle string) string {
	if count > 1 {
		return "mots de passe " + participle + "s"
	}
	return "mot de passe " + participle
}

func clipPasswords(passwords []string) error {
	if err := copyToClipboard(strings.Join(passwords, "\r\n")); err != nil {
		return err
	}
	if !isTerminal(os.Stdout) {
		return nil
	}
	fmt.Print("\n" + header(len(passwords), "copié", " dans le presse-papier") + "\n")
	return nil
}

func printPasswords(passwords []string) {
	if !isTerminal(os.Stdout) {
		fmt.Println(strings.Join(passwords, "\n"))
		return
	}

	lines := make([]string, len(passwords))
	for i, password := range passwords {
		lines[i] = bulletStyle.Render("› ") + passwordStyle.Render(password)
	}
	fmt.Print("\n" + header(len(passwords), "généré", "") + "\n" + boxStyle.Render(strings.Join(lines, "\n")) + "\n")
}

func exportPasswords(path string, force bool, passwords []string) error {
	var fileContent strings.Builder
	for i, password := range passwords {
		fmt.Fprintf(&fileContent, "%d: %s\n", i+1, password)
	}
	return writeExport(path, force, fileContent.String(), len(passwords))
}

func writeExport(path string, force bool, fileContent string, passwordCount int) error {
	if _, err := os.Stat(path); err == nil && !force {
		overwrite, err := confirmOverwrite(path)
		if err != nil {
			return err
		}
		if !overwrite {
			printExportCancelled(path)
			return nil
		}
	}

	if err := os.WriteFile(path, []byte(fileContent), 0o600); err != nil {
		return err
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if !isTerminal(os.Stdout) {
		fmt.Println(absolutePath)
		return nil
	}
	fmt.Print("\n" + header(passwordCount, "exporté", " vers") + "\n" + boxStyle.Render(passwordStyle.Render(absolutePath)) + "\n")
	return nil
}

func printExportCancelled(path string) {
	if !isTerminal(os.Stdout) {
		fmt.Fprintln(os.Stderr, "export annulé :", path, "n'a pas été modifié")
		return
	}
	fmt.Print("\n" + labelStyle.Render("export annulé") + "\n" + boxStyle.Render(passwordStyle.Render(path)+" n'a pas été modifié") + "\n")
}

func confirmOverwrite(path string) (bool, error) {
	if !isTerminal(os.Stdin) {
		return false, fmt.Errorf("%s existe déjà, utilisez -force pour l'écraser", path)
	}
	finalPrompt, err := tea.NewProgram(overwritePrompt{path: path}, tea.WithOutput(os.Stderr)).Run()
	if err != nil {
		return false, err
	}
	return finalPrompt.(overwritePrompt).confirmed, nil
}

type overwritePrompt struct {
	path      string
	answered  bool
	confirmed bool
}

func (p overwritePrompt) Init() tea.Cmd { return nil }

func (p overwritePrompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, isKey := msg.(tea.KeyMsg)
	if !isKey {
		return p, nil
	}
	switch key.String() {
	case "o", "O", "y", "Y":
		p.answered = true
		p.confirmed = true
		return p, tea.Quit
	case "n", "N", "enter", "esc", "ctrl+c":
		p.answered = true
		return p, tea.Quit
	}
	return p, nil
}

func (p overwritePrompt) View() string {
	if p.answered {
		return ""
	}
	return "\n" + labelStyle.Render("Le fichier") + " " + passwordStyle.Render(p.path) +
		" existe déjà. L'écraser ? " + bulletStyle.Render("[o/N]") + "\n"
}

package config

import (
	"errors"
	"flag"
	"fmt"
	"unicode"

	"le-password/password"
)

const (
	defaultLength    = 16
	defaultCount     = 1
	DefaultSeparator = "-"
	MaxLength        = 1024
	maxConsoleCount  = 100
	MaxExportCount   = 1000
)

type Options struct {
	Length      int
	Count       int
	ExportPath  string
	Force       bool
	NoSymbols   bool
	NoLower     bool
	NoUpper     bool
	NoDigits    bool
	NoAmbiguous bool
	Symbols     string
	Exclude     string
	MinLower    int
	MinUpper    int
	MinDigits   int
	MinSymbols  int
	Clip        bool
	JSON        bool
	CSV         bool
	DigitsOnly  bool
	GroupSize   int
	Separator   string
	StartLetter bool
	NoRepeat    bool
	Prefix      string
	Suffix      string
	Hex         bool
	Base32      bool
	Base64      bool
	OpenUI      bool
}

func Parse() Options {
	var opts Options
	flag.Usage = printUsage
	flag.IntVar(&opts.Length, "l", defaultLength, "`longueur` de chaque mot de passe, entre 4 et 1024")
	flag.IntVar(&opts.Count, "n", defaultCount, "`nombre` de mots de passe à générer, jusqu'à 100 en console, 1000 avec -export")
	flag.StringVar(&opts.ExportPath, "export", "", "écrit les mots de passe dans ce `fichier` au lieu de les afficher")
	flag.BoolVar(&opts.Force, "force", false, "écrase le fichier d'export sans demander confirmation")
	flag.BoolVar(&opts.NoSymbols, "no-symbols", false, "n'utilise aucun symbole")
	flag.BoolVar(&opts.NoAmbiguous, "no-ambiguous", false, "exclut les caractères faciles à confondre ("+password.AmbiguousChars+")")
	flag.StringVar(&opts.Symbols, "symbols", "", "utilise ces `symboles` à la place de "+password.DefaultSymbols+" (ASCII uniquement)")
	flag.BoolVar(&opts.NoLower, "no-lower", false, "n'utilise aucune minuscule")
	flag.BoolVar(&opts.NoUpper, "no-upper", false, "n'utilise aucune majuscule")
	flag.BoolVar(&opts.NoDigits, "no-digits", false, "n'utilise aucun chiffre")
	flag.BoolVar(&opts.DigitsOnly, "digits", false, "n'utilise que des chiffres, par exemple pour un code PIN")
	flag.StringVar(&opts.Exclude, "exclude", "", "retire ces `caractères` de tous les mots de passe")
	flag.IntVar(&opts.MinLower, "min-lower", 0, "impose au moins `n` minuscules")
	flag.IntVar(&opts.MinUpper, "min-upper", 0, "impose au moins `n` majuscules")
	flag.IntVar(&opts.MinDigits, "min-digits", 0, "impose au moins `n` chiffres")
	flag.IntVar(&opts.MinSymbols, "min-symbols", 0, "impose au moins `n` symboles")
	flag.BoolVar(&opts.Clip, "clip", false, "copie les mots de passe dans le presse-papier sans les afficher")
	flag.IntVar(&opts.GroupSize, "group", 0, "sépare chaque mot de passe en groupes de `n` caractères")
	flag.StringVar(&opts.Separator, "sep", DefaultSeparator, "`texte` placé entre les groupes de -group")
	flag.BoolVar(&opts.JSON, "json", false, "écrit les mots de passe au format JSON")
	flag.BoolVar(&opts.CSV, "csv", false, "écrit les mots de passe au format CSV (colonnes index,password)")
	flag.BoolVar(&opts.StartLetter, "start-letter", false, "le premier caractère est toujours une lettre")
	flag.BoolVar(&opts.NoRepeat, "no-repeat", false, "interdit deux caractères identiques consécutifs")
	flag.StringVar(&opts.Prefix, "prefix", "", "ajoute ce `texte` au début de chaque mot de passe")
	flag.StringVar(&opts.Suffix, "suffix", "", "ajoute ce `texte` à la fin de chaque mot de passe")
	flag.BoolVar(&opts.Hex, "hex", false, "n'utilise que 0-9 et a-f")
	flag.BoolVar(&opts.Base32, "base32", false, "n'utilise que A-Z et 2-7")
	flag.BoolVar(&opts.Base64, "base64", false, "n'utilise que A-Z, a-z, 0-9, + et /")
	flag.BoolVar(&opts.OpenUI, "openui", false, "ouvre l'interface interactive, préremplie avec les autres options")
	flag.Parse()
	return opts
}

func CheckOutputOptions(opts Options) error {
	if opts.Clip && opts.ExportPath != "" {
		return errors.New("-clip et -export ne peuvent pas être utilisés ensemble")
	}
	if opts.JSON && opts.CSV {
		return errors.New("-json et -csv ne peuvent pas être utilisés ensemble")
	}
	if opts.Clip && (opts.JSON || opts.CSV) {
		return errors.New("-clip ne peut pas être utilisé avec -json ou -csv")
	}
	return checkCount(opts)
}

func checkAffix(flagName, text string) error {
	for _, char := range text {
		if unicode.IsControl(char) {
			return fmt.Errorf("%s ne peut pas contenir de caractère de contrôle", flagName)
		}
	}
	return nil
}

func checkCount(opts Options) error {
	if opts.ExportPath != "" {
		if opts.Count > MaxExportCount {
			return fmt.Errorf("le nombre doit être d'au plus %d", MaxExportCount)
		}
		return nil
	}
	if opts.Count > maxConsoleCount {
		return fmt.Errorf("le nombre doit être d'au plus %d (jusqu'à %d avec -export)", maxConsoleCount, MaxExportCount)
	}
	return nil
}

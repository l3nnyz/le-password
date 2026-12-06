package config

import (
	"errors"
	"fmt"

	"le-password/password"
)

func BuildCharset(opts Options) (password.Charset, error) {
	alphabet, err := selectAlphabet(opts)
	if err != nil {
		return password.Charset{}, err
	}
	if alphabet != "" {
		chars := password.NewCharset(password.CharsetSpec{
			Alphabet:    alphabet,
			NoAmbiguous: opts.NoAmbiguous,
			Exclude:     opts.Exclude,
			StartLetter: opts.StartLetter,
			NoRepeat:    opts.NoRepeat,
		})
		if err := chars.Validate(); err != nil {
			return password.Charset{}, err
		}
		return chars, nil
	}
	if opts.DigitsOnly {
		if opts.NoDigits {
			return password.Charset{}, errors.New("-digits et -no-digits ne peuvent pas être utilisés ensemble")
		}
		if opts.Symbols != "" {
			return password.Charset{}, errors.New("-digits et -symbols ne peuvent pas être utilisés ensemble")
		}
		opts.NoLower = true
		opts.NoUpper = true
		opts.NoSymbols = true
	}
	if opts.NoSymbols && opts.Symbols != "" {
		return password.Charset{}, errors.New("-no-symbols et -symbols ne peuvent pas être utilisés ensemble")
	}
	symbols := password.DefaultSymbols
	if opts.NoSymbols {
		symbols = ""
	}
	if opts.Symbols != "" {
		customSymbols, err := password.ParseSymbols(opts.Symbols)
		if err != nil {
			return password.Charset{}, err
		}
		symbols = customSymbols
	}
	if err := checkMinimums(opts); err != nil {
		return password.Charset{}, err
	}
	chars := password.NewCharset(password.CharsetSpec{
		Symbols:     symbols,
		NoLower:     opts.NoLower,
		NoUpper:     opts.NoUpper,
		NoDigits:    opts.NoDigits,
		NoAmbiguous: opts.NoAmbiguous,
		Exclude:     opts.Exclude,
		MinLower:    opts.MinLower,
		MinUpper:    opts.MinUpper,
		MinDigits:   opts.MinDigits,
		MinSymbols:  opts.MinSymbols,
		StartLetter: opts.StartLetter,
		NoRepeat:    opts.NoRepeat,
	})
	if err := chars.Validate(); err != nil {
		return password.Charset{}, err
	}
	return chars, nil
}

func selectAlphabet(opts Options) (string, error) {
	encodings := []struct {
		flagName string
		enabled  bool
		alphabet string
	}{
		{"-hex", opts.Hex, password.HexAlphabet},
		{"-base32", opts.Base32, password.Base32Alphabet},
		{"-base64", opts.Base64, password.Base64Alphabet},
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
		{"-digits", opts.DigitsOnly},
		{"-symbols", opts.Symbols != ""},
		{"-no-symbols", opts.NoSymbols},
		{"-no-lower", opts.NoLower},
		{"-no-upper", opts.NoUpper},
		{"-no-digits", opts.NoDigits},
		{"-min-lower", opts.MinLower != 0},
		{"-min-upper", opts.MinUpper != 0},
		{"-min-digits", opts.MinDigits != 0},
		{"-min-symbols", opts.MinSymbols != 0},
	}
	for _, incompatible := range incompatibles {
		if incompatible.used {
			return "", fmt.Errorf("%s et %s ne peuvent pas être utilisés ensemble", selectedFlag, incompatible.flagName)
		}
	}
	return selected, nil
}

func checkMinimums(opts Options) error {
	minimums := []struct {
		flagName string
		minimum  int
		disabled bool
	}{
		{"-min-lower", opts.MinLower, opts.NoLower},
		{"-min-upper", opts.MinUpper, opts.NoUpper},
		{"-min-digits", opts.MinDigits, opts.NoDigits},
		{"-min-symbols", opts.MinSymbols, opts.NoSymbols},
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

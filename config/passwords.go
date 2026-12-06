package config

import (
	"errors"
	"fmt"

	"le-password/format"
	"le-password/password"
)

func StructuredOutput(opts Options, passwords []string) (string, bool) {
	if opts.JSON {
		return format.JSON(passwords), true
	}
	if opts.CSV {
		return format.CSV(passwords), true
	}
	return "", false
}

func RenderExport(opts Options, passwords []string) string {
	if document, isStructured := StructuredOutput(opts, passwords); isStructured {
		return document
	}
	return format.NumberedList(passwords)
}

func FormattedPasswords(opts Options, chars password.Charset) ([]string, error) {
	if opts.GroupSize < 0 {
		return nil, errors.New("-group ne peut pas être négatif")
	}
	if opts.Separator == "" {
		return nil, errors.New("-sep ne peut pas être vide")
	}
	if err := checkAffix("-prefix", opts.Prefix); err != nil {
		return nil, err
	}
	if err := checkAffix("-suffix", opts.Suffix); err != nil {
		return nil, err
	}
	if opts.Length > MaxLength {
		return nil, fmt.Errorf("la longueur doit être d'au plus %d", MaxLength)
	}
	passwords, err := password.GenerateMany(chars, opts.Length, opts.Count)
	if err != nil {
		return nil, err
	}
	for i, generated := range passwords {
		if opts.GroupSize > 0 {
			generated = format.Group(generated, opts.GroupSize, opts.Separator)
		}
		passwords[i] = opts.Prefix + generated + opts.Suffix
	}
	return passwords, nil
}

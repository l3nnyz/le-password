package ui

import "le-password/config"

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

func formStateFrom(opts config.Options) formState {
	state := formState{
		length:        opts.Length,
		count:         opts.Count,
		lower:         !opts.NoLower,
		upper:         !opts.NoUpper,
		digits:        !opts.NoDigits,
		symbols:       !opts.NoSymbols,
		customSymbols: opts.Symbols,
		noAmbiguous:   opts.NoAmbiguous,
		exclude:       opts.Exclude,
		minLower:      opts.MinLower,
		minUpper:      opts.MinUpper,
		minDigits:     opts.MinDigits,
		minSymbols:    opts.MinSymbols,
		startLetter:   opts.StartLetter,
		noRepeat:      opts.NoRepeat,
		groupSize:     opts.GroupSize,
		separator:     opts.Separator,
		prefix:        opts.Prefix,
		suffix:        opts.Suffix,
		exportPath:    opts.ExportPath,
		force:         opts.Force,
	}
	switch {
	case opts.DigitsOnly:
		state.alphabet = alphabetDigits
	case opts.Hex:
		state.alphabet = alphabetHex
	case opts.Base32:
		state.alphabet = alphabetBase32
	case opts.Base64:
		state.alphabet = alphabetBase64
	}
	switch {
	case opts.JSON:
		state.exportFormat = exportJSON
	case opts.CSV:
		state.exportFormat = exportCSV
	}
	return state
}

func (s formState) toOptions() config.Options {
	opts := config.Options{
		Length:      s.length,
		Count:       s.count,
		NoAmbiguous: s.noAmbiguous,
		Exclude:     s.exclude,
		StartLetter: s.startLetter,
		NoRepeat:    s.noRepeat,
		GroupSize:   s.groupSize,
		Separator:   config.DefaultSeparator,
		Prefix:      s.prefix,
		Suffix:      s.suffix,
		JSON:        s.exportFormat == exportJSON,
		CSV:         s.exportFormat == exportCSV,
		ExportPath:  s.exportPath,
		Force:       s.force,
	}
	if s.groupSize > 0 {
		opts.Separator = s.separator
	}
	switch s.alphabet {
	case alphabetDigits:
		opts.DigitsOnly = true
		opts.MinDigits = s.minDigits
	case alphabetHex:
		opts.Hex = true
	case alphabetBase32:
		opts.Base32 = true
	case alphabetBase64:
		opts.Base64 = true
	default:
		s.applyCharacterClasses(&opts)
	}
	return opts
}

func (s formState) applyCharacterClasses(opts *config.Options) {
	opts.NoLower = !s.lower
	opts.NoUpper = !s.upper
	opts.NoDigits = !s.digits
	opts.NoSymbols = !s.symbols
	if s.lower {
		opts.MinLower = s.minLower
	}
	if s.upper {
		opts.MinUpper = s.minUpper
	}
	if s.digits {
		opts.MinDigits = s.minDigits
	}
	if s.symbols {
		opts.Symbols = s.customSymbols
		opts.MinSymbols = s.minSymbols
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

package password

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const (
	lowercaseLetters = "abcdefghijklmnopqrstuvwxyz"
	uppercaseLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits           = "0123456789"
	DefaultSymbols   = "!@#$%^&*()-_=+[]{};:,.<>?/~"
	AmbiguousChars   = "0Oo1lI"
	HexAlphabet      = "0123456789abcdef"
	Base32Alphabet   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	Base64Alphabet   = uppercaseLetters + lowercaseLetters + digits + "+/"
)

type charClass struct {
	chars   string
	minimum int
}

type Charset struct {
	classes     []charClass
	pool        string
	startLetter bool
	noRepeat    bool
}

type CharsetSpec struct {
	Alphabet    string
	Symbols     string
	NoLower     bool
	NoUpper     bool
	NoDigits    bool
	NoAmbiguous bool
	Exclude     string
	MinLower    int
	MinUpper    int
	MinDigits   int
	MinSymbols  int
	StartLetter bool
	NoRepeat    bool
}

func NewCharset(spec CharsetSpec) Charset {
	classes := []charClass{{spec.Alphabet, 0}}
	if spec.Alphabet == "" {
		classes = standardClasses(spec)
	}
	return assembleCharset(spec, classes)
}

func standardClasses(spec CharsetSpec) []charClass {
	var classes []charClass
	if !spec.NoLower {
		classes = append(classes, charClass{lowercaseLetters, spec.MinLower})
	}
	if !spec.NoUpper {
		classes = append(classes, charClass{uppercaseLetters, spec.MinUpper})
	}
	if !spec.NoDigits {
		classes = append(classes, charClass{digits, spec.MinDigits})
	}
	if spec.Symbols != "" {
		classes = append(classes, charClass{spec.Symbols, spec.MinSymbols})
	}
	return classes
}

func assembleCharset(spec CharsetSpec, classes []charClass) Charset {
	excluded := spec.Exclude
	if spec.NoAmbiguous {
		excluded += AmbiguousChars
	}
	var pool strings.Builder
	for i, class := range classes {
		classes[i].chars = removeChars(class.chars, excluded)
		pool.WriteString(classes[i].chars)
	}
	return Charset{classes: classes, pool: pool.String(), startLetter: spec.StartLetter, noRepeat: spec.NoRepeat}
}

func (c Charset) Validate() error {
	if len(c.classes) == 0 {
		return errors.New("aucun caractère disponible avec ces options")
	}
	for _, class := range c.classes {
		if class.chars == "" {
			return errors.New("une catégorie de caractères est vide avec ces options")
		}
	}
	if c.startLetter && !c.hasLetters() {
		return errors.New("-start-letter nécessite des minuscules ou des majuscules")
	}
	return nil
}

func (c Charset) hasLetters() bool {
	return strings.ContainsFunc(c.pool, unicode.IsLetter)
}

func (c Charset) requiredLength() int {
	required := 0
	for _, class := range c.classes {
		required += max(1, class.minimum)
	}
	return required
}

func removeChars(source, excluded string) string {
	return strings.Map(func(char rune) rune {
		if strings.ContainsRune(excluded, char) {
			return -1
		}
		return char
	}, source)
}

func ParseSymbols(raw string) (string, error) {
	var symbols strings.Builder
	for _, char := range raw {
		isAsciiSymbol := char <= unicode.MaxASCII && (unicode.IsPunct(char) || unicode.IsSymbol(char))
		if !isAsciiSymbol {
			return "", fmt.Errorf("caractère %q refusé dans -symbols (symboles ASCII uniquement)", char)
		}
		if !strings.ContainsRune(symbols.String(), char) {
			symbols.WriteRune(char)
		}
	}
	return symbols.String(), nil
}

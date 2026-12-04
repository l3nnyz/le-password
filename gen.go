package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unsafe"
)

const (
	lowercaseLetters = "abcdefghijklmnopqrstuvwxyz"
	uppercaseLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits           = "0123456789"
	defaultSymbols   = "!@#$%^&*()-_=+[]{};:,.<>?/~"
	ambiguousChars   = "0Oo1lI"
)

type charset struct {
	classes []string
	pool    string
}

type charsetSpec struct {
	symbols     string
	noLower     bool
	noUpper     bool
	noDigits    bool
	noAmbiguous bool
}

func newCharset(spec charsetSpec) charset {
	var classes []string
	if !spec.noLower {
		classes = append(classes, lowercaseLetters)
	}
	if !spec.noUpper {
		classes = append(classes, uppercaseLetters)
	}
	if !spec.noDigits {
		classes = append(classes, digits)
	}
	if spec.symbols != "" {
		classes = append(classes, spec.symbols)
	}
	if spec.noAmbiguous {
		for i, class := range classes {
			classes[i] = removeChars(class, ambiguousChars)
		}
	}
	return charset{classes: classes, pool: strings.Join(classes, "")}
}

func removeChars(source, excluded string) string {
	return strings.Map(func(char rune) rune {
		if strings.ContainsRune(excluded, char) {
			return -1
		}
		return char
	}, source)
}

func parseSymbols(raw string) (string, error) {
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

const rngBufferSize = 4096

type rng struct {
	buf []byte
	pos int
}

func newRNG() *rng {
	return &rng{buf: make([]byte, rngBufferSize), pos: rngBufferSize}
}

func (r *rng) uint32() (uint32, error) {
	if r.pos+4 > len(r.buf) {
		if err := randomBytes(r.buf); err != nil {
			return 0, err
		}
		r.pos = 0
	}
	randomWord := binary.LittleEndian.Uint32(r.buf[r.pos:])
	r.pos += 4
	return randomWord, nil
}

func randomBytes(buf []byte) error {
	status, _, _ := BCryptGenRandom.Call(
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		bcryptUseSystemPreferredRNG,
	)
	if status != 0 {
		return fmt.Errorf("échec de BCryptGenRandom (NTSTATUS 0x%08X)", uint32(status))
	}
	return nil
}

func randomIndex(r *rng, n int) (int, error) {
	limit := ^uint32(0) - (^uint32(0) % uint32(n))
	for {
		randomWord, err := r.uint32()
		if err != nil {
			return 0, err
		}
		if randomWord < limit {
			return int(randomWord % uint32(n)), nil
		}
	}
}

func generate(r *rng, chars charset, length int) (string, error) {
	if length < len(chars.classes) {
		return "", fmt.Errorf("la longueur doit être d'au moins %d", len(chars.classes))
	}

	password := make([]byte, 0, length)
	pick := func(set string) error {
		i, err := randomIndex(r, len(set))
		if err != nil {
			return err
		}
		password = append(password, set[i])
		return nil
	}

	for _, set := range chars.classes {
		if err := pick(set); err != nil {
			return "", err
		}
	}
	for len(password) < length {
		if err := pick(chars.pool); err != nil {
			return "", err
		}
	}

	for i := len(password) - 1; i > 0; i-- {
		j, err := randomIndex(r, i+1)
		if err != nil {
			return "", err
		}
		password[i], password[j] = password[j], password[i]
	}
	return string(password), nil
}

func GenerateMany(chars charset, length, count int) ([]string, error) {
	if count < 1 {
		return nil, errors.New("le nombre doit être d'au moins 1")
	}
	r := newRNG()
	passwords := make([]string, 0, count)
	for i := 0; i < count; i++ {
		password, err := generate(r, chars, length)
		if err != nil {
			return nil, err
		}
		passwords = append(passwords, password)
	}
	return passwords, nil
}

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
	hexAlphabet      = "0123456789abcdef"
	base32Alphabet   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	base64Alphabet   = uppercaseLetters + lowercaseLetters + digits + "+/"
)

type charClass struct {
	chars   string
	minimum int
}

type charset struct {
	classes     []charClass
	pool        string
	startLetter bool
	noRepeat    bool
}

type charsetSpec struct {
	alphabet    string
	symbols     string
	noLower     bool
	noUpper     bool
	noDigits    bool
	noAmbiguous bool
	exclude     string
	minLower    int
	minUpper    int
	minDigits   int
	minSymbols  int
	startLetter bool
	noRepeat    bool
}

func newCharset(spec charsetSpec) charset {
	classes := []charClass{{spec.alphabet, 0}}
	if spec.alphabet == "" {
		classes = standardClasses(spec)
	}
	return assembleCharset(spec, classes)
}

func standardClasses(spec charsetSpec) []charClass {
	var classes []charClass
	if !spec.noLower {
		classes = append(classes, charClass{lowercaseLetters, spec.minLower})
	}
	if !spec.noUpper {
		classes = append(classes, charClass{uppercaseLetters, spec.minUpper})
	}
	if !spec.noDigits {
		classes = append(classes, charClass{digits, spec.minDigits})
	}
	if spec.symbols != "" {
		classes = append(classes, charClass{spec.symbols, spec.minSymbols})
	}
	return classes
}

func assembleCharset(spec charsetSpec, classes []charClass) charset {
	excluded := spec.exclude
	if spec.noAmbiguous {
		excluded += ambiguousChars
	}
	var pool strings.Builder
	for i, class := range classes {
		classes[i].chars = removeChars(class.chars, excluded)
		pool.WriteString(classes[i].chars)
	}
	return charset{classes: classes, pool: pool.String(), startLetter: spec.startLetter, noRepeat: spec.noRepeat}
}

func (c charset) validate() error {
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

func (c charset) hasLetters() bool {
	return strings.ContainsFunc(c.pool, unicode.IsLetter)
}

func (c charset) requiredLength() int {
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

const (
	rngBufferSize     = 4096
	maxRepeatAttempts = 100
)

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
	required := chars.requiredLength()
	if length < required {
		return "", fmt.Errorf("la longueur doit être d'au moins %d", required)
	}
	for attempt := 0; attempt < maxRepeatAttempts; attempt++ {
		password, err := draw(r, chars, length)
		if err != nil {
			return "", err
		}
		if !chars.noRepeat {
			return string(password), nil
		}
		separated, err := separateRepeats(r, password, chars.startLetter)
		if err != nil {
			return "", err
		}
		if separated {
			return string(password), nil
		}
	}
	return "", errors.New("impossible de générer un mot de passe sans caractères répétés avec ces options")
}

func draw(r *rng, chars charset, length int) ([]byte, error) {
	password := make([]byte, 0, length)
	pick := func(set string) error {
		i, err := randomIndex(r, len(set))
		if err != nil {
			return err
		}
		password = append(password, set[i])
		return nil
	}

	for _, class := range chars.classes {
		for n := 0; n < max(1, class.minimum); n++ {
			if err := pick(class.chars); err != nil {
				return nil, err
			}
		}
	}
	for len(password) < length {
		if err := pick(chars.pool); err != nil {
			return nil, err
		}
	}

	for i := len(password) - 1; i > 0; i-- {
		j, err := randomIndex(r, i+1)
		if err != nil {
			return nil, err
		}
		password[i], password[j] = password[j], password[i]
	}
	if chars.startLetter {
		if err := moveLetterFirst(r, chars, password); err != nil {
			return nil, err
		}
	}
	return password, nil
}

func moveLetterFirst(r *rng, chars charset, password []byte) error {
	if unicode.IsLetter(rune(password[0])) {
		return nil
	}
	var letterPositions []int
	for i, char := range password {
		if unicode.IsLetter(rune(char)) {
			letterPositions = append(letterPositions, i)
		}
	}
	if len(letterPositions) == 0 {
		return writeRandomLetterFirst(r, chars, password)
	}
	chosen, err := randomIndex(r, len(letterPositions))
	if err != nil {
		return err
	}
	position := letterPositions[chosen]
	password[0], password[position] = password[position], password[0]
	return nil
}

func separateRepeats(r *rng, password []byte, keepFirst bool) (bool, error) {
	for position := 1; position < len(password); position++ {
		if password[position] != password[position-1] {
			continue
		}
		swapped, err := swapWithCompatible(r, password, position, keepFirst)
		if err != nil || !swapped {
			return false, err
		}
	}
	return true, nil
}

func swapWithCompatible(r *rng, password []byte, position int, keepFirst bool) (bool, error) {
	start, err := randomIndex(r, len(password))
	if err != nil {
		return false, err
	}
	for offset := 0; offset < len(password); offset++ {
		candidate := (start + offset) % len(password)
		if candidate == 0 && keepFirst {
			continue
		}
		if canSwap(password, position, candidate) {
			password[position], password[candidate] = password[candidate], password[position]
			return true, nil
		}
	}
	return false, nil
}

func canSwap(password []byte, position, candidate int) bool {
	if candidate == position || abs(candidate-position) == 1 {
		return false
	}
	moved := password[candidate]
	stays := password[position]
	if moved == stays {
		return false
	}
	if moved == password[position-1] {
		return false
	}
	if position+1 < len(password) && moved == password[position+1] {
		return false
	}
	if candidate > 0 && stays == password[candidate-1] {
		return false
	}
	if candidate+1 < len(password) && stays == password[candidate+1] {
		return false
	}
	return true
}

func abs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}

func writeRandomLetterFirst(r *rng, chars charset, password []byte) error {
	var poolLetters []byte
	for i := 0; i < len(chars.pool); i++ {
		if unicode.IsLetter(rune(chars.pool[i])) {
			poolLetters = append(poolLetters, chars.pool[i])
		}
	}
	chosen, err := randomIndex(r, len(poolLetters))
	if err != nil {
		return err
	}
	password[0] = poolLetters[chosen]
	return nil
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

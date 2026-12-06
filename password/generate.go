package password

import (
	"errors"
	"fmt"
	"unicode"
)

const maxRepeatAttempts = 100

func generate(r *rng, chars Charset, length int) (string, error) {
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

func draw(r *rng, chars Charset, length int) ([]byte, error) {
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

func moveLetterFirst(r *rng, chars Charset, password []byte) error {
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

func writeRandomLetterFirst(r *rng, chars Charset, password []byte) error {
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

func GenerateMany(chars Charset, length, count int) ([]string, error) {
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

package console

import (
	"fmt"
	"os"
	"strings"

	"le-password/clipboard"
)

func ClipPasswords(passwords []string) error {
	if err := clipboard.Copy(strings.Join(passwords, "\r\n")); err != nil {
		return err
	}
	if !IsTerminal(os.Stdout) {
		return nil
	}
	fmt.Print("\n" + Header(len(passwords), "copié", " dans le presse-papier") + "\n")
	return nil
}

func PrintPasswords(passwords []string) {
	if !IsTerminal(os.Stdout) {
		fmt.Println(strings.Join(passwords, "\n"))
		return
	}

	lines := make([]string, len(passwords))
	for i, password := range passwords {
		lines[i] = BulletStyle.Render("› ") + PasswordStyle.Render(password)
	}
	fmt.Print("\n" + Header(len(passwords), "généré", "") + "\n" + BoxStyle.Render(strings.Join(lines, "\n")) + "\n")
}

package console

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

func WriteExport(path string, force bool, fileContent string, passwordCount int) error {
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
	if !IsTerminal(os.Stdout) {
		fmt.Println(absolutePath)
		return nil
	}
	fmt.Print("\n" + Header(passwordCount, "exporté", " vers") + "\n" + BoxStyle.Render(PasswordStyle.Render(absolutePath)) + "\n")
	return nil
}

func printExportCancelled(path string) {
	if !IsTerminal(os.Stdout) {
		fmt.Fprintln(os.Stderr, "export annulé :", path, "n'a pas été modifié")
		return
	}
	fmt.Print("\n" + LabelStyle.Render("export annulé") + "\n" + BoxStyle.Render(PasswordStyle.Render(path)+" n'a pas été modifié") + "\n")
}

func confirmOverwrite(path string) (bool, error) {
	if !IsTerminal(os.Stdin) {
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
	return "\n" + LabelStyle.Render("Le fichier") + " " + PasswordStyle.Render(p.path) +
		" existe déjà. L'écraser ? " + BulletStyle.Render("[o/N]") + "\n"
}

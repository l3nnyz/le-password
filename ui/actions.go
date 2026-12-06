package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"le-password/clipboard"
	"le-password/config"
	"le-password/console"
)

func (f *passwordForm) generate() {
	opts := f.state.toOptions()
	chars, err := config.BuildCharset(opts)
	if err == nil {
		f.passwords, err = config.FormattedPasswords(opts, chars)
	}
	f.generationErr = err
	if err != nil {
		f.passwords = nil
	}
}

func (f *passwordForm) copyPasswords() {
	if len(f.passwords) == 0 {
		f.notice = notice{"aucun mot de passe à copier", errorStyle}
		return
	}
	if err := clipboard.Copy(strings.Join(f.passwords, "\r\n")); err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	copied := strconv.Itoa(len(f.passwords)) + " " + console.PasswordLabel(len(f.passwords), "copié")
	f.notice = notice{copied + " dans le presse-papier, hors historique Windows", successStyle}
}

func (f *passwordForm) exportPasswords() {
	if len(f.passwords) == 0 {
		f.notice = notice{"aucun mot de passe à exporter", errorStyle}
		return
	}
	path := f.state.exportPath
	if path == "" {
		path = f.state.defaultExportPath()
	}
	if _, err := os.Stat(path); err == nil && !f.state.force {
		f.pendingExport = path
		f.notice = notice{path + " existe déjà. L'écraser ? [o/N]", warningStyle}
		return
	}
	f.writeExport(path)
}

func (f *passwordForm) answerOverwrite(key tea.KeyMsg) {
	path := f.pendingExport
	f.pendingExport = ""
	switch key.String() {
	case "o", "O", "y", "Y":
		f.writeExport(path)
		return
	}
	f.notice = notice{"export annulé : " + path + " n'a pas été modifié", mutedStyle}
}

func (f *passwordForm) writeExport(path string) {
	document := config.RenderExport(f.state.toOptions(), f.passwords)
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		f.notice = notice{err.Error(), errorStyle}
		return
	}
	exported := strconv.Itoa(len(f.passwords)) + " " + console.PasswordLabel(len(f.passwords), "exporté")
	f.notice = notice{exported + " vers " + absolutePath, successStyle}
}

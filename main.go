package main

import (
	"flag"
	"fmt"
	"os"

	"le-password/config"
	"le-password/console"
	"le-password/ui"
)

func main() {
	opts := config.Parse()
	launch := run
	if opts.OpenUI || (flag.NFlag() == 0 && flag.NArg() == 0 && console.HasOwnConsole()) {
		launch = ui.Open
	}
	if err := launch(opts); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}

func run(opts config.Options) error {
	if err := config.CheckOutputOptions(opts); err != nil {
		return err
	}
	chars, err := config.BuildCharset(opts)
	if err != nil {
		return err
	}
	passwords, err := config.FormattedPasswords(opts, chars)
	if err != nil {
		return err
	}
	if opts.ExportPath != "" {
		return console.WriteExport(opts.ExportPath, opts.Force, config.RenderExport(opts, passwords), len(passwords))
	}
	if document, isStructured := config.StructuredOutput(opts, passwords); isStructured {
		fmt.Print(document)
		return nil
	}
	if opts.Clip {
		return console.ClipPasswords(passwords)
	}
	console.PrintPasswords(passwords)
	return nil
}

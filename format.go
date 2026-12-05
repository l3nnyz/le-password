package main

import (
	"strconv"
	"strings"
)

func renderJSON(passwords []string) string {
	var document strings.Builder
	document.WriteString("[\n")
	for i, password := range passwords {
		document.WriteString("  " + strconv.Quote(password))
		if i < len(passwords)-1 {
			document.WriteString(",")
		}
		document.WriteString("\n")
	}
	document.WriteString("]\n")
	return document.String()
}

func structuredOutput(opts options, passwords []string) (string, bool) {
	if opts.json {
		return renderJSON(passwords), true
	}
	if opts.csv {
		return renderCSV(passwords), true
	}
	return "", false
}

func renderExport(opts options, passwords []string) string {
	if document, isStructured := structuredOutput(opts, passwords); isStructured {
		return document
	}
	return renderNumberedList(passwords)
}

func renderNumberedList(passwords []string) string {
	var document strings.Builder
	for i, password := range passwords {
		document.WriteString(strconv.Itoa(i+1) + ": " + password + "\n")
	}
	return document.String()
}

func renderCSV(passwords []string) string {
	var document strings.Builder
	document.WriteString("index,password\n")
	for i, password := range passwords {
		quoted := `"` + strings.ReplaceAll(password, `"`, `""`) + `"`
		document.WriteString(strconv.Itoa(i+1) + "," + quoted + "\n")
	}
	return document.String()
}

func groupPassword(password string, groupSize int, separator string) string {
	var grouped strings.Builder
	for start := 0; start < len(password); start += groupSize {
		if start > 0 {
			grouped.WriteString(separator)
		}
		grouped.WriteString(password[start:min(start+groupSize, len(password))])
	}
	return grouped.String()
}

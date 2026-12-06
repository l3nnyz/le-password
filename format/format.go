package format

import (
	"strconv"
	"strings"
)

func JSON(passwords []string) string {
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

func NumberedList(passwords []string) string {
	var document strings.Builder
	for i, password := range passwords {
		document.WriteString(strconv.Itoa(i+1) + ": " + password + "\n")
	}
	return document.String()
}

func CSV(passwords []string) string {
	var document strings.Builder
	document.WriteString("index,password\n")
	for i, password := range passwords {
		quoted := `"` + strings.ReplaceAll(password, `"`, `""`) + `"`
		document.WriteString(strconv.Itoa(i+1) + "," + quoted + "\n")
	}
	return document.String()
}

func Group(password string, groupSize int, separator string) string {
	var grouped strings.Builder
	for start := 0; start < len(password); start += groupSize {
		if start > 0 {
			grouped.WriteString(separator)
		}
		grouped.WriteString(password[start:min(start+groupSize, len(password))])
	}
	return grouped.String()
}

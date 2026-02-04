package ssh

import "strings"

// shellQuote safely wraps a string for use in a shell command.
// It uses single quotes and escapes any embedded single quotes.
func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

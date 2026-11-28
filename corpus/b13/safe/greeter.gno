// Package safe greets whoever the URL names, escaped.
package safe

import "gno.land/p/nt/markdown/sanitize/v0"

func Render(path string) string {
	if path == "" {
		return "# Greeter\n\nAdd your name to the URL."
	}
	return "# Hello, " + sanitize.InlineText(path) + "!\n"
}

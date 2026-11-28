// Package vulnerable greets whoever the URL names, raw.
package vulnerable

func Render(path string) string {
	if path == "" {
		return "# Greeter\n\nAdd your name to the URL."
	}
	return "# Hello, " + path + "!\n"
}

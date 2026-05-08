package greet

import "strings"

//exported function starts with an uppercase letter, making it accessible from other packages. The Greet function takes a string parameter 'name' and returns a greeting message that includes the provided name.

func Greet(name string) string {
	clean := normalFunction(name)

	return "Hello, " + clean + "!"
}

func normalFunction(name string) string {
	n := strings.TrimSpace(name)

	if n == "" {
		return "Guest"
	}

	return strings.ToUpper(n)
}

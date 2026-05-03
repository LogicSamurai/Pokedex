package repl
import "strings"

func cleanInput(text string) []string {
	if len(text) == 0 {
		return []string{}
	}
	
	// first convert to lowercase
	text = strings.ToLower(text)
	
	// using Fields directly remove all the spaces including between, before, after
	words := strings.Fields(text)

	return words
}
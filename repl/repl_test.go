package repl
import "testing"


func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input:"  hello  world  ",
			expected: []string{"hello","world"},
		},
		{
			input:"Charmander BULBASUR PiKaChU",
			expected: []string{"charmander","bulbasur","pikachu"},
		},
		{
			input:"hello world",
			expected: []string{"hello","world"},
		},
	}
	
	// Now lets iterate over the cases and compare the values
	for _, c := range cases {
		actual := cleanInput(c.input)
		
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			
			if word != expectedWord {
				t.Fatalf("expected: %v, actual: %v",expectedWord, word)
			}
		}
	}
}
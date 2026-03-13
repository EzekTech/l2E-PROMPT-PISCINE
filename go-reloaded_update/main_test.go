package main

import (
	"os"
	"strings"
	"testing"
)

// pipeline runs the full text transformation pipeline, mirroring main.go
func pipeline(text string) string {
	text = ApplyHex(text)
	text = ApplyBin(text)
	text = ApplyCase(text)
	text = FixPunctuation(text)
	text = FixArticles(text)
	return text
}

// ─────────────────────────────────────────────
// HEX AND BIN TESTS
// ─────────────────────────────────────────────

func TestApplyHex(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1E (hex) files were added", "30 files were added"},
		{"Simply add 42 (hex)", "Simply add 66"},
		{"FF (hex)", "255"},
		{"0 (hex)", "0"},
		{"a (hex)", "10"},
		{"1e (HEX) files", "30 files"},
		{"1E (Hex) files", "30 files"},
		{"A (hex) plus F (hex)", "10 plus 15"},
		{"FFFF (hex)", "65535"},
		{"100 (hex)", "256"},
		{"hello world", "hello world"},
	}
	for _, tt := range tests {
		result := ApplyHex(tt.input)
		if result != tt.expected {
			t.Errorf("ApplyHex(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

func TestApplyBin(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"It has been 10 (bin) years", "It has been 2 years"},
		{"add 10 (bin)", "add 2"},
		{"1010 (bin)", "10"},
		{"0 (bin)", "0"},
		{"1 (bin)", "1"},
		{"11111111 (bin)", "255"},
		{"10 (BIN) years", "2 years"},
		{"10 (bin) and 11 (bin)", "2 and 3"},
		{"1111111111111111 (bin)", "65535"},
		{"hello world", "hello world"},
	}
	for _, tt := range tests {
		result := ApplyBin(tt.input)
		if result != tt.expected {
			t.Errorf("ApplyBin(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

// ─────────────────────────────────────────────
// CASE TESTS
// ─────────────────────────────────────────────

func TestApplyCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Ready, set, go (up) !", "Ready, set, GO !"},
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		{"Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		{"This is so exciting (up, 2)", "This is SO EXCITING"},
		{"it (cap) was the best", "It was the best"},
		{"hello (up)", "HELLO"},
		{"hello world (up, 2)", "HELLO WORLD"},
		{"a b c d (up, 3)", "a B C D"},
		{"HELLO WORLD (low, 2)", "hello world"},
		{"A B C D (low, 3)", "A b c d"},
		{"hello world (cap, 2)", "Hello World"},
		{"hi (up, 10)", "HI"},
		{"hello (up) world (low)", "HELLO world"},
		{"foo (cap) bar (up)", "Foo BAR"},
		{"hello world", "hello world"},
	}
	for _, tt := range tests {
		result := ApplyCase(tt.input)
		if result != tt.expected {
			t.Errorf("ApplyCase(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"HELLO", "Hello"},
		{"hELLO", "Hello"},
		{"a", "A"},
		{"", ""},
		{"already", "Already"},
	}
	for _, tt := range tests {
		result := capitalize(tt.input)
		if result != tt.expected {
			t.Errorf("capitalize(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

// ─────────────────────────────────────────────
// PUNCTUATION TESTS
// ─────────────────────────────────────────────

func TestFixStandardPunctuation(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"I was sitting over there ,and then BAMM !!", "I was sitting over there, and then BAMM!!"},
		{"hello ,world", "hello, world"},
		{"hello .world", "hello. world"},
		{"hello !world", "hello! world"},
		{"hello ?world", "hello? world"},
		{"hello :world", "hello: world"},
		{"hello ;world", "hello; world"},
		{"hello   ,world", "hello, world"},
		{"hello, world", "hello, world"},
		{"hello .", "hello."},
		{"hello !", "hello!"},
		{"hello ?", "hello?"},
		{"one ,two ,three", "one, two, three"},
		{"Hello : world ; test", "Hello: world; test"},
	}
	for _, tt := range tests {
		result := FixPunctuation(tt.input)
		if result != tt.expected {
			t.Errorf("TestFixStandardPunctuation(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

func TestFixEllipsisAndGroups(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"I was thinking ... You were right", "I was thinking... You were right"},
		{"Punctuation tests are ... kinda boring", "Punctuation tests are... kinda boring"},
		{"I was thinking... You were right", "I was thinking... You were right"},
		{"what !? no way", "what!? no way"},
		{"yes !! great", "yes!! great"},
		{"wait . . . now", "wait... now"},
	}
	for _, tt := range tests {
		result := FixPunctuation(tt.input)
		if result != tt.expected {
			t.Errorf("TestFixEllipsisAndGroups(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

func TestFixSingleQuotes(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"I am exactly how they describe me: ' awesome '", "I am exactly how they describe me: 'awesome'"},
		{"As Elton John said: ' I am the most well-known homosexual in the world '", "As Elton John said: 'I am the most well-known homosexual in the world'"},
		{"say ' hello ' to me", "say 'hello' to me"},
		{"it was ' a great day ' indeed", "it was 'a great day' indeed"},
		{"say 'hello' to me", "say 'hello' to me"},
		{"' wow ' and ' nice '", "'wow' and 'nice'"},
	}
	for _, tt := range tests {
		result := FixPunctuation(tt.input)
		if result != tt.expected {
			t.Errorf("TestFixSingleQuotes(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

// ─────────────────────────────────────────────
// ARTICLES TESTS
// ─────────────────────────────────────────────

func TestIsVowelOrH(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"apple", true},
		{"elephant", true},
		{"igloo", true},
		{"orange", true},
		{"umbrella", true},
		{"hour", true},
		{"hello", true},
		{"Apple", true},
		{"Hour", true},
		{"book", false},
		{"cat", false},
		{"dog", false},
		{"123", false},
		{"", false},
	}
	for _, tt := range tests {
		result := isVowelOrH(tt.input)
		if result != tt.expected {
			t.Errorf("isVowelOrH(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestFixArticles(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"There it was. A amazing rock!", "There it was. An amazing rock!"},
		{"There is no greater agony than bearing a untold story inside you.", "There is no greater agony than bearing an untold story inside you."},
		{"I ate a apple.", "I ate an apple."},
		{"I ate a egg.", "I ate an egg."},
		{"I ate a ice cream.", "I ate an ice cream."},
		{"I ate a orange.", "I ate an orange."},
		{"I ate a umbrella.", "I ate an umbrella."},
		{"She is a hero.", "She is an hero."},
		{"It was a honour.", "It was an honour."},
		{"A apple a day.", "An apple a day."},
		{"I have a cat.", "I have a cat."},
		{"I have a dog.", "I have a dog."},
		{"I saw a elephant and a owl.", "I saw an elephant and an owl."},
		{"I ate an apple.", "I ate an apple."},
		{"a Amazing thing", "an Amazing thing"},
		{"That is a", "That is a"},
	}
	for _, tt := range tests {
		result := FixArticles(tt.input)
		if result != tt.expected {
			t.Errorf("TestFixArticles(%q)\n  got  %q\n  want %q", tt.input, result, tt.expected)
		}
	}
}

// ─────────────────────────────────────────────
// INTEGRATION TESTS — full pipeline
// ─────────────────────────────────────────────

func TestSpecExample1_CaseModifiers(t *testing.T) {
	input := "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair."
	expected := "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 1 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample2_HexAndBin(t *testing.T) {
	input := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	expected := "Simply add 66 and 2 and you will see the result is 68."
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 2 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample3_ArticleCorrection(t *testing.T) {
	input := "There is no greater agony than bearing a untold story inside you."
	expected := "There is no greater agony than bearing an untold story inside you."
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 3 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample4_Punctuation(t *testing.T) {
	input := "Punctuation tests are ... kinda boring ,what do you think ?"
	expected := "Punctuation tests are... kinda boring, what do you think?"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 4 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample5_SingleQuotes(t *testing.T) {
	input := "I am exactly how they describe me: ' awesome '"
	expected := "I am exactly how they describe me: 'awesome'"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 5 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample6_MultiWordSingleQuotes(t *testing.T) {
	input := "As Elton John said: ' I am the most well-known homosexual in the world '"
	expected := "As Elton John said: 'I am the most well-known homosexual in the world'"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 6 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample7_AmazingRock(t *testing.T) {
	input := "There it was. A amazing rock!"
	expected := "There it was. An amazing rock!"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 7 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample8_PunctuationSpacing(t *testing.T) {
	input := "I was sitting over there ,and then BAMM !!"
	expected := "I was sitting over there, and then BAMM!!"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 8 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestSpecExample9_Ellipsis(t *testing.T) {
	input := "I was thinking ... You were right"
	expected := "I was thinking... You were right"
	result := pipeline(input)
	if result != expected {
		t.Errorf("Spec Example 9 failed:\n  got  %q\n  want %q", result, expected)
	}
}

func TestCombinedPipeline(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"hex + punctuation", "The value 1E (hex) is correct ,right ?", "The value 30 is correct, right?"},
		{"bin + article", "It took 10 (bin) hours and a entire day.", "It took 2 hours and an entire day."},
		{"multiple hex", "A (hex) plus F (hex) equals 1A (hex)", "10 plus 15 equals 26"},
		{"cap + article", "a amazing bridge (cap)", "an amazing Bridge"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pipeline(tt.input)
			if result != tt.expected {
				t.Errorf("got  %q\nwant %q", result, tt.expected)
			}
		})
	}
}

func TestFileIO(t *testing.T) {
	input := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	expected := "Simply add 66 and 2 and you will see the result is 68."

	inFile := "/tmp/test_input.txt"
	outFile := "/tmp/test_output.txt"

	err := os.WriteFile(inFile, []byte(input), 0o644)
	if err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}
	defer os.Remove(inFile)
	defer os.Remove(outFile)

	data, err := os.ReadFile(inFile)
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	result := pipeline(string(data))

	err = os.WriteFile(outFile, []byte(result), 0o644)
	if err != nil {
		t.Fatalf("failed to write output file: %v", err)
	}

	outData, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if strings.TrimSpace(string(outData)) != expected {
		t.Errorf("FileIO failed:\n  got  %q\n  want %q", string(outData), expected)
	}
}

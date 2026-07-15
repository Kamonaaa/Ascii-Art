package main

import (
	"os"
	"strings"
	"testing"
)

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"Valid Simple String", "Hello World", false},
		{"Valid with Literal Newline", "Hello\\nWorld", false},
		{"Invalid Non-ASCII character", "Hello ñ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateInput(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateInput() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSlashNHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"Standard text", "Hello", []string{"Hello"}},
		{"Normal split", "Hello\\nWorld", []string{"Hello", "World"}},
		{"Trailing newline", "Hello\\n", []string{"Hello", ""}},
		{"Standalone newline preserved", "\\n", []string{"", ""}},
		{"Consecutive intermediate newlines", "One\\n\\nTwo", []string{"One", "", "Two"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := slashNHandling(tt.input)
			if len(result) != len(tt.expected) {
				t.Fatalf("Expected length %d, got %d", len(tt.expected), len(result))
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("At index %d: expected %q, got %q", i, tt.expected[i], result[i])
				}
			}
		})
	}
}

func TestBuildBannerMap(t *testing.T) {
	dummyFileContent := strings.Repeat("dummyData\n", 855)
	charMap := buildBannerMap(dummyFileContent)	

	tests := []struct {
		name      string
		char      byte
		wantFirst string
		wantLast  string
	}{
		{"Space Character", ' ', "dummyData", "dummyData"},
		{"Letter A", 'A', "dummyData", "dummyData"},
		{"Letter Z", 'Z', "dummyData", "dummyData"},
		{"Tilde", '~', "dummyData", "dummyData"},
		// {"Newline", '\n', "dummyData", "dummyData"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			art, ok := charMap[tt.char]
			if !ok {
				t.Fatalf("Character %q was not found in map", tt.char)
			}
			if art[0] != tt.wantFirst || art[7] != tt.wantLast {
				t.Errorf("Mismatch for %q: got %q...%q", tt.char, art[0], art[7])
			}
		})
	}
}


// bencmarks using different map key and value types (map[rune][]string reports 101 allocations and map[byte][8]string reports 13 allocations)
func BenchmarkBuildBannerMap(b *testing.B) {

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		b.Fatal(err)
	}
	content := string(data)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buildBannerMap(content)
	}
}



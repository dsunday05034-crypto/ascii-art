package main

import (
	"strings"
	"testing"
)

func TestPrintAscii(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		banner   string
		contains string // Check if result contains a specific expected pattern
		wantErr  bool
	}{
		{
			name:    "Empty input",
			input:   "",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "Single newline",
			input:   "\\n",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:   "Basic_word",
			input:  "Hello",
			banner: "standard.txt",
			// This matches the middle bar of the 'H' and the 'e' from my output
			contains: "| |__| |",
			wantErr:  false,
		},
		{
			name:    "Invalid banner file",
			input:   "test",
			banner:  "non_existent.txt",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := printAscii(tt.banner, tt.input)

			// Check if we expected an error
			if (err != nil) != tt.wantErr {
				t.Fatalf("printAscii() error = %v, wantErr %v", err, tt.wantErr)
			}

			// If no error, check the content
			if err == nil {
				if tt.name == "Single newline" && got != "\n" {
					t.Errorf("Expected single newline, got %q", got)
				}
				if tt.contains != "" && !strings.Contains(got, tt.contains) {
					t.Errorf("Result did not contain expected pattern. Got:\n%s", got)
				}
			}
		})
	}
}

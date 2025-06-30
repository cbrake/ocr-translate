package main

import (
	"testing"
)

func TestFormatTextWithDateBreaks(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Full month name with day in parentheses",
			input:    "Some text before January 6 (Tuesday): Meeting details here.",
			expected: "Some text before \n\nJanuary 6 (Tuesday): Meeting details here.",
		},
		{
			name:     "Abbreviated month with day in parentheses",
			input:    "Some text Jan. 8 (Thursday): Meeting details.",
			expected: "Some text \n\nJan. 8 (Thursday): Meeting details.",
		},
		{
			name:     "Number with day in parentheses",
			input:    "Text before 15. (Monday): Content after.",
			expected: "Text before \n\n15. (Monday): Content after.",
		},
		{
			name:     "Multiple dates in sequence",
			input:    "January 1st (New Year): First meeting. January 2nd (Friday): Second meeting.",
			expected: "January 1st (New Year): First meeting. \n\nJanuary 2nd (Friday): Second meeting.",
		},
		{
			name:     "Month without parentheses",
			input:    "Text before January 15th and more text.",
			expected: "Text before \n\nJanuary 15th and more text.",
		},
		{
			name:     "Mixed date formats",
			input:    "Start January 5 (Monday): Meeting. Then Jan. 8 (Thursday): Another meeting. Finally 12. (Saturday): Last meeting.",
			expected: "Start \n\nJanuary 5 (Monday): Meeting. Then \n\nJan. 8 (Thursday): Another meeting. Finally \n\n12. (Saturday): Last meeting.",
		},
		{
			name:     "German month names",
			input:    "Meeting on Januar 15 was important.",
			expected: "Meeting on \n\nJanuar 15 was important.",
		},
		{
			name:     "No dates present",
			input:    "This text has no dates in it at all.",
			expected: "This text has no dates in it at all.",
		},
		{
			name:     "Bible references should not match",
			input:    "Reading from Romans 8:33 and John 9:16 today.",
			expected: "Reading from Romans 8:33 and John 9:16 today.",
		},
		{
			name:     "Date at beginning of text",
			input:    "January 1st (New Year): This starts the text.",
			expected: "January 1st (New Year): This starts the text.",
		},
		{
			name:     "Multiple newlines cleanup",
			input:    "Text before\n\n\nJanuary 5 (Monday): Meeting.",
			expected: "Text before\n\nJanuary 5 (Monday): Meeting.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatTextWithDateBreaks(tt.input)
			if result != tt.expected {
				t.Errorf("formatTextWithDateBreaks() = %q, want %q", result, tt.expected)
			}
		})
	}
}
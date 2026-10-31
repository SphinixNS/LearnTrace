package repository

import "testing"

func TestEscapeLike(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "teks biasa tanpa wildcard",
			input:    "budi santoso",
			expected: "budi santoso",
		},
		{
			name:     "wildcard persen",
			input:    "100%",
			expected: `100\%`,
		},
		{
			name:     "wildcard underscore",
			input:    "user_name",
			expected: `user\_name`,
		},
		{
			name:     "karakter backslash",
			input:    `domain\user`,
			expected: `domain\\user`,
		},
		{
			name:     "kombinasi semua wildcard",
			input:    `%test_sample\done%`,
			expected: `\%test\_sample\\done\%`,
		},
		{
			name:     "string kosong",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeLike(tt.input)
			if got != tt.expected {
				t.Errorf("escapeLike(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

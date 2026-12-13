package quack

import "testing"

func TestTextWidth(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"ascii", "hello", 5},
		{"wide", "界", 2},
		{"combining", "e\u0301", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := textWidth(tt.in); got != tt.want {
				t.Fatalf("textWidth(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

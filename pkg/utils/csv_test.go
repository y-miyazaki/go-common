package utils // nolint:revive

import "testing"

func TestEscapeCSVFormula(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty", value: "", want: ""},
		{name: "plain text", value: "web=1", want: "web=1"},
		{name: "formula", value: `=HYPERLINK("https://example.com")`, want: `'=HYPERLINK("https://example.com")`},
		{name: "plus", value: "+cmd", want: "'+cmd"},
		{name: "minus", value: "-cmd", want: "'-cmd"},
		{name: "at", value: "@SUM(A1)", want: "'@SUM(A1)"},
		{name: "tab", value: "\t=1", want: "'\t=1"},
		{name: "carriage return", value: "\r=1", want: "'\r=1"},
		{name: "line feed", value: "\n=1", want: "'\n=1"},
		{name: "lone minus", value: "-", want: "-"},
		{name: "negative number", value: "-1", want: "-1"},
		{name: "signed decimal", value: "+1.5", want: "+1.5"},
		{name: "number followed by a formula", value: "-1+cmd", want: "'-1+cmd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := EscapeCSVFormula(tt.value); got != tt.want {
				t.Fatalf("EscapeCSVFormula(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

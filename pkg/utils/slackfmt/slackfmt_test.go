package slackfmt

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncate(t *testing.T) {
	t.Parallel()

	suffixRunes := utf8.RuneCountInString(TruncatedSuffix)
	tests := []struct {
		name     string
		input    string
		maxRunes int
		want     string
	}{
		{name: "empty input", input: "", maxRunes: 20, want: ""},
		{name: "at the limit is unchanged", input: strings.Repeat("a", 20), maxRunes: 20, want: strings.Repeat("a", 20)},
		{name: "over the limit is cut with suffix", input: strings.Repeat("a", 21), maxRunes: 20, want: strings.Repeat("a", 20-suffixRunes) + TruncatedSuffix},
		{name: "multibyte runes are counted as one", input: strings.Repeat("あ", 21), maxRunes: 20, want: strings.Repeat("あ", 20-suffixRunes) + TruncatedSuffix},
		{name: "half entity is dropped", input: "ab&amp;" + strings.Repeat("c", 30), maxRunes: suffixRunes + 4, want: "ab" + TruncatedSuffix},
		{name: "whole entity is kept", input: "&lt;" + strings.Repeat("c", 30), maxRunes: suffixRunes + 4, want: "&lt;" + TruncatedSuffix},
		{name: "limit not above suffix returns suffix", input: strings.Repeat("a", 50), maxRunes: suffixRunes, want: TruncatedSuffix},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Truncate(tt.input, tt.maxRunes)
			if got != tt.want {
				t.Fatalf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxRunes, got, tt.want)
			}
			if tt.maxRunes > suffixRunes && utf8.RuneCountInString(got) > tt.maxRunes {
				t.Fatalf("Truncate() rune count = %d, want <= %d", utf8.RuneCountInString(got), tt.maxRunes)
			}
		})
	}
}

func TestLink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		url   string
		label string
		want  string
	}{
		{name: "plain link", url: "https://example.com/a", label: "alarm", want: "<https://example.com/a|alarm>"},
		{name: "ampersand in url is escaped", url: "https://example.com/?a=1&b=2", label: "x", want: "<https://example.com/?a=1&amp;b=2|x>"},
		{name: "label cannot break markup", url: "https://example.com", label: "<!channel>|y>", want: "<https://example.com|&lt;!channel&gt;|y&gt;>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Link(tt.url, tt.label); got != tt.want {
				t.Fatalf("Link(%q, %q) = %q, want %q", tt.url, tt.label, got, tt.want)
			}
		})
	}
}

func TestBold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "link is wrapped", in: "<https://example.com|title>", want: "*<https://example.com|title>*"},
		{name: "empty text gives bare markers", in: "", want: "**"},
		{name: "text is not escaped again", in: "a&amp;b", want: "*a&amp;b*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Bold(tt.in); got != tt.want {
				t.Fatalf("Bold(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCodeBlockAndField(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("<", MaxFieldRunes*2)
	tests := []struct {
		name     string
		got      string
		wantPre  string
		wantPost string
		maxRunes int
	}{
		{name: "code block escapes and fences", got: CodeBlock("x```<!here>"), wantPre: "```x'''&lt;!here&gt;```", maxRunes: MaxCodeBlockRunes + 6},
		{name: "long code block is cut inside the fences", got: CodeBlock(long), wantPre: "```&lt;", wantPost: TruncatedSuffix + "```", maxRunes: MaxCodeBlockRunes + 6},
		{name: "field escapes", got: Field("<!channel>"), wantPre: "&lt;!channel&gt;", maxRunes: MaxFieldRunes},
		{name: "long field is cut", got: Field(long), wantPre: "&lt;", wantPost: TruncatedSuffix, maxRunes: MaxFieldRunes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !strings.HasPrefix(tt.got, tt.wantPre) {
				t.Fatalf("got prefix %q, want %q", tt.got[:min(len(tt.got), 40)], tt.wantPre)
			}
			if tt.wantPost != "" && !strings.HasSuffix(tt.got, tt.wantPost) {
				t.Fatalf("got suffix %q, want %q", tt.got[max(0, len(tt.got)-40):], tt.wantPost)
			}
			if n := utf8.RuneCountInString(tt.got); n > tt.maxRunes {
				t.Fatalf("rune count = %d, want <= %d", n, tt.maxRunes)
			}
		})
	}
}

func TestEscapeText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty input", input: "", want: ""},
		{name: "plain text is unchanged", input: "i-0123 stopped", want: "i-0123 stopped"},
		{name: "broadcast mention is neutralized", input: "<!channel> hi", want: "&lt;!channel&gt; hi"},
		{name: "link markup is neutralized", input: "<https://evil.example|ticket>", want: "&lt;https://evil.example|ticket&gt;"},
		{name: "ampersand is escaped first", input: "a&lt;b", want: "a&amp;lt;b"},
		{name: "multibyte text is preserved", input: "エラー <x>", want: "エラー &lt;x&gt;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := EscapeText(tt.input); got != tt.want {
				t.Fatalf("EscapeText(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestEscapeCodeBlock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty input", input: "", want: ""},
		{name: "plain json is unchanged", input: `{"a": 1}`, want: `{"a": 1}`},
		{name: "fence cannot close the block", input: "x```<!here>```", want: "x'''&lt;!here&gt;'''"},
		{name: "two backticks are kept", input: "a``b", want: "a``b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := EscapeCodeBlock(tt.input); got != tt.want {
				t.Fatalf("EscapeCodeBlock(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

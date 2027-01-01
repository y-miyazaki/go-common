package logger

import "testing"

func TestSanitizeURLString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "path only", input: "/users/1", want: "/users/1"},
		{name: "plain query is unchanged", input: "/users?page=2&q=a%20b", want: "/users?page=2&q=a%20b"},
		{
			name:  "presigned url",
			input: "https://b.s3.amazonaws.com/k?X-Amz-Expires=60&X-Amz-Credential=AKIA&X-Amz-Signature=abc",
			want:  "https://b.s3.amazonaws.com/k?X-Amz-Expires=60&X-Amz-Credential=REDACTED&X-Amz-Signature=REDACTED",
		},
		{name: "escaped key", input: "/cb?access%5Ftoken=abc&id=1", want: "/cb?access%5Ftoken=REDACTED&id=1"},
		{name: "bearer value with percent-encoded space", input: "/a?q=Bearer%20abc", want: "/a?q=REDACTED"},
		{name: "bearer value with plus", input: "/a?q=Bearer+abc", want: "/a?q=REDACTED"},
		{name: "undecodable value", input: "/a?q=%zz", want: "/a?q=REDACTED"},
		{name: "fragment", input: "/a?x=1#access_token=abc", want: "/a?x=1#REDACTED"},
		{name: "assertions", input: "/cb?client_assertion=a&jwt=b&SAMLResponse=c", want: "/cb?client_assertion=REDACTED&jwt=REDACTED&SAMLResponse=REDACTED"},
		{name: "nested presigned url", input: "/login?next=https%3A%2F%2Fb.s3.amazonaws.com%2Fk%3FX-Amz-Signature%3Dabc&id=1", want: "/login?next=REDACTED&id=1"},
		{name: "nested unescaped url", input: "/login?next=/cb?access_token=abc&id=1", want: "/login?next=REDACTED&id=1"},
		{name: "nested url fragment", input: "/login?next=%2Fcb%23access_token%3Dabc", want: "/login?next=REDACTED"},
		{name: "nested url user info", input: "/login?next=https%3A%2F%2Fu%3Ap%40example.com", want: "/login?next=REDACTED"},
		{name: "nested url escaped twice", input: "/login?next=%252Fcb%253Ftoken%253Dabc", want: "/login?next=REDACTED"},
		{name: "nested url escaped beyond the limit", input: "/login?next=%25252525252Fcb", want: "/login?next=REDACTED"},
		{name: "nested url without parameters is unchanged", input: "/login?next=https%3A%2F%2Fexample.com%2Fhome", want: "/login?next=https%3A%2F%2Fexample.com%2Fhome"},
		{name: "plain text and email are unchanged", input: "/s?q=why%3F&mail=a%40example.com&rate=100%25", want: "/s?q=why%3F&mail=a%40example.com&rate=100%25"},
		{name: "user password", input: "https://user:pass@example.com/", want: "https://user:xxxxx@example.com/"}, // pragma: allowlist secret
		{name: "invalid url", input: "http://[::1", want: "[REDACTED]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := SanitizeURLString(tt.input); got != tt.want {
				t.Fatalf("SanitizeURLString(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSanitizeURL_Nil(t *testing.T) {
	t.Parallel()
	if got := SanitizeURL(nil); got != "" {
		t.Errorf("SanitizeURL(nil) = %q, want empty", got)
	}
}

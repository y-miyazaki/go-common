// Package slackfmt formats untrusted values for Slack mrkdwn text.
//
// Rules for callers:
//   - Escape every value that does not come from this code with EscapeText (or CodeBlock / Field,
//     which escape for you).
//   - Keep every text that may be long within Slack's limits with the same cut rule: count runes
//     (Slack counts characters, not bytes), never split an escape entity, and end a cut text
//     with TruncatedSuffix.
package slackfmt

import (
	"strings"
	"unicode/utf8"
)

const (
	// MaxCodeBlockRunes is the size limit, in runes, of the text inside a code block built by CodeBlock.
	// Slack rejects a section text over 3000 characters; this leaves room for a title and the fences.
	MaxCodeBlockRunes = 1800
	// MaxFieldRunes is the size limit, in runes, of a value built by Field.
	// Slack rejects a section field or attachment field text over 2000 characters.
	MaxFieldRunes = 1900
	// TruncatedSuffix ends every text cut by Truncate.
	TruncatedSuffix = "\n...(truncated)"

	// boldMarker opens and closes bold text in Slack mrkdwn.
	boldMarker = "*"
	// codeFence opens and closes a Slack code block.
	codeFence = "```"
	// maxEntityLen is the length of the longest escape entity EscapeText produces ("&amp;").
	maxEntityLen = len("&amp;")
)

// textEscaper replaces the three characters Slack treats as control characters in mrkdwn.
var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// EscapeText escapes &, < and > in s so Slack renders it literally.
// The result cannot open a link, a user or channel mention, or a <!here>/<!channel> broadcast.
// Apply it to every value that does not come from this code (events, user input, API data);
// do not apply it to markup the caller builds on purpose, such as <url|label> links.
func EscapeText(s string) string {
	return textEscaper.Replace(s)
}

// EscapeCodeBlock escapes s like EscapeText and also replaces every run of three backticks
// with three single quotes, so s can be placed inside a code block without closing it early.
func EscapeCodeBlock(s string) string {
	return strings.ReplaceAll(EscapeText(s), codeFence, "'''")
}

// Truncate returns s unchanged when it has at most maxRunes runes. Otherwise it cuts s so that the
// result, including TruncatedSuffix, has at most maxRunes runes. The cut never splits a rune or an
// escape entity produced by EscapeText (for example "&amp;"). Pass text already escaped with
// EscapeText: a raw "&" within the last few bytes before the cut is treated as half an entity and
// dropped. maxRunes must be larger than the
// rune count of TruncatedSuffix; a smaller value returns TruncatedSuffix alone.
func Truncate(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	keep := maxRunes - utf8.RuneCountInString(TruncatedSuffix)
	if keep <= 0 {
		return TruncatedSuffix
	}
	cut := 0
	for i := range s {
		if keep == 0 {
			cut = i
			break
		}
		keep--
	}
	head := s[:cut]
	// Do not leave half an entity such as "&am" at the end.
	if amp := strings.LastIndexByte(head, '&'); amp >= 0 && amp >= len(head)-maxEntityLen && !strings.Contains(head[amp:], ";") {
		head = head[:amp]
	}
	return head + TruncatedSuffix
}

// Link returns a Slack link <url|label>. Both parts are escaped with EscapeText, as Slack requires
// for & < > inside a link, so neither an untrusted URL nor an untrusted label can break the markup.
func Link(rawURL, label string) string {
	return "<" + EscapeText(rawURL) + "|" + EscapeText(label) + ">"
}

// Bold returns s wrapped in Slack bold markers (*s*). It does not escape s: pass markup built
// on purpose (such as a Link) or text already escaped with EscapeText.
func Bold(s string) string {
	return boldMarker + s + boldMarker
}

// CodeBlock returns s as a Slack code block: escaped with EscapeCodeBlock and cut with Truncate
// to MaxCodeBlockRunes.
func CodeBlock(s string) string {
	return codeFence + Truncate(EscapeCodeBlock(s), MaxCodeBlockRunes) + codeFence
}

// Field returns s escaped with EscapeText and cut with Truncate to MaxFieldRunes, for a section
// field or attachment field value.
func Field(s string) string {
	return Truncate(EscapeText(s), MaxFieldRunes)
}

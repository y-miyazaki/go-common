package utils // nolint:revive

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

const maxByteMultiplier = 3

// ErrUndefinedTypeToConvert is returned when ConvertToString receives an unsupported type.
var ErrUndefinedTypeToConvert = errors.New("undefined type to convert")

// GetStringCount gets the number of characters in a person's view.
func GetStringCount(str string) int {
	return uniseg.GraphemeClusterCount(str)
}

// CheckStringCount checks if the specified string length has been exceeded.
func CheckStringCount(str string, maxLen int) bool {
	gcc := uniseg.GraphemeClusterCount(str)
	if gcc < 1 || maxLen < gcc {
		return false
	}
	// check byte length.
	return len(str) <= maxLen*maxByteMultiplier
}

// SliceUTF8 returns the first pos characters of str, counted like GetStringCount
// (a character made of several code points, such as an emoji with a modifier, is never split).
func SliceUTF8(str string, pos int) string {
	rest := str
	state := -1
	for i := 0; i < pos && rest != ""; i++ {
		_, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
	}
	return str[:len(str)-len(rest)]
}

// SliceUTF8AddString returns SliceUTF8(str, pos) and appends addString only when str was cut.
func SliceUTF8AddString(str string, pos int, addString string) string {
	head := SliceUTF8(str, pos)
	if head == str {
		return str
	}
	return head + addString
}

// SplitCommaList splits a comma-separated list, trims spaces, and drops empty and repeated elements.
// It keeps the order and returns nil when no element remains.
func SplitCommaList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" && !slices.Contains(out, part) {
			out = append(out, part)
		}
	}
	return out
}

// ConvertToString converts a basic type to a string type.
func ConvertToString(input any) (string, error) {
	var output string
	var err error
	switch v := input.(type) {
	case int:
		output = strconv.Itoa(v)
	case bool:
		output = strconv.FormatBool(v)
	case float32:
		output = fmt.Sprintf("%f", v)
	case float64:
		output = fmt.Sprintf("%f", v)
	case string:
		output = v
	default:
		// Wrap a static error with the concrete type to preserve type info while avoiding dynamic errors.
		err = fmt.Errorf("%w: %T", ErrUndefinedTypeToConvert, v)
	}
	return output, err
}

// GetStringFromReadCloser gets string
func GetStringFromReadCloser(r io.ReadCloser) (string, error) {
	b, err := GetBufferFromReadCloser(r)
	if err != nil {
		return "", err //nolint:wrapcheck // already wrapped in this package
	}
	return string(b), nil
}

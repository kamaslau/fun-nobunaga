//go:build windows

package win32

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func TestUTF16BytesToString(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want string
	}{
		{"empty", nil, ""},
		{"nul only", []byte{0, 0}, ""},
		{"ascii", append(utf16LE("HIGHDPIAWARE"), 0, 0), "HIGHDPIAWARE"},
		{"cjk bmp", append(utf16LE("\u5f00\u59cb\u9009\u5355"), 0, 0), "\u5f00\u59cb\u9009\u5355"},
		{"stops at first nul", append(append(utf16LE("a"), 0, 0), utf16LE("b")...), "a"},
		{"odd trailing byte", append(utf16LE("ab"), 0x41), "ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := utf16BytesToString(tt.in); got != tt.want {
				t.Fatalf("utf16BytesToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFileTimeToTime verifies the FILETIME epoch and tick conversion.
// See docs/win32.md ("Process lookup and time conversion") for the rules.
func TestFileTimeToTime(t *testing.T) {
	epoch := fileTimeToTime(fileTime{dwLowDateTime: 0, dwHighDateTime: 0})
	want := time.Unix(-11644473600, 0).UTC()
	if !epoch.Equal(want) {
		t.Fatalf("zero FILETIME = %v, want %v", epoch, want)
	}

	ticks := int64(134116992001234567)
	got := fileTimeToTime(fileTime{
		dwLowDateTime:  uint32(ticks),
		dwHighDateTime: uint32(ticks >> 32),
	})
	want = time.Date(2026, 1, 1, 0, 0, 0, 123456700, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("FILETIME(%d) = %v, want %v", ticks, got, want)
	}
}

func utf16LE(s string) []byte {
	words := utf16.Encode([]rune(s))
	out := make([]byte, len(words)*2)
	for i, w := range words {
		binary.LittleEndian.PutUint16(out[i*2:], w)
	}
	return out
}

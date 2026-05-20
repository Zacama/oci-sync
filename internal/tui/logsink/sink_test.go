package logsink

import (
	"strings"
	"testing"
)

func TestWriteSplitsLines(t *testing.T) {
	s := New(10)
	if _, err := s.Write([]byte("alpha\nbeta\ngamma\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	lines := s.Lines()
	if got, want := len(lines), 3; got != want {
		t.Fatalf("len=%d want %d (lines=%q)", got, want, lines)
	}
	if lines[0] != "alpha" || lines[1] != "beta" || lines[2] != "gamma" {
		t.Fatalf("lines=%q", lines)
	}
}

func TestPartialLineBuffersUntilNewline(t *testing.T) {
	s := New(10)
	s.Write([]byte("hel"))
	s.Write([]byte("lo\nworld"))
	if got, want := s.Len(), 1; got != want {
		t.Fatalf("after partial+newline len=%d want %d", got, want)
	}
	if got := s.Lines()[0]; got != "hello" {
		t.Fatalf("first line=%q want hello", got)
	}
	s.Write([]byte("\n"))
	if got, want := s.Len(), 2; got != want {
		t.Fatalf("after closing 'world' len=%d want %d", got, want)
	}
}

func TestRingBufferEvictsOldest(t *testing.T) {
	s := New(3)
	for _, line := range []string{"a", "b", "c", "d", "e"} {
		s.Write([]byte(line + "\n"))
	}
	lines := s.Lines()
	if got := strings.Join(lines, ","); got != "c,d,e" {
		t.Fatalf("lines=%q want c,d,e", got)
	}
}

func TestClearEmptiesBuffer(t *testing.T) {
	s := New(3)
	s.Write([]byte("foo\nbar\n"))
	s.Clear()
	if got := s.Len(); got != 0 {
		t.Fatalf("after Clear len=%d want 0", got)
	}
}

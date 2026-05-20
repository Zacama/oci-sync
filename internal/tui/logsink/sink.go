// Package logsink provides an io.Writer that retains the last N log lines
// in memory. It is used to redirect charm.land/log/v2 output while the TUI
// owns the alternate screen.
package logsink

import (
	"bytes"
	"sync"
)

// Sink is a thread-safe ring buffer of log lines.
type Sink struct {
	mu      sync.Mutex
	max     int
	lines   []string
	pending bytes.Buffer
}

// New constructs a Sink that keeps at most max lines.
func New(max int) *Sink {
	if max <= 0 {
		max = 200
	}
	return &Sink{max: max, lines: make([]string, 0, max)}
}

// Write splits incoming bytes on newlines and stores complete lines.
// Partial lines are buffered until the next newline.
func (s *Sink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(p)
	s.pending.Write(p)
	for {
		buf := s.pending.Bytes()
		i := bytes.IndexByte(buf, '\n')
		if i < 0 {
			break
		}
		line := string(buf[:i])
		s.appendLocked(line)
		_ = s.pending.Next(i + 1)
	}
	return n, nil
}

func (s *Sink) appendLocked(line string) {
	if len(s.lines) == s.max {
		copy(s.lines, s.lines[1:])
		s.lines = s.lines[:s.max-1]
	}
	s.lines = append(s.lines, line)
}

// Lines returns a snapshot of the current lines.
func (s *Sink) Lines() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.lines))
	copy(out, s.lines)
	return out
}

// Len returns the number of buffered lines.
func (s *Sink) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.lines)
}

// Clear drops all buffered lines.
func (s *Sink) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = s.lines[:0]
	s.pending.Reset()
}

//go:build darwin || linux

package terminals

import (
	"bytes"
	"slices"
	"strconv"
)

const maxPendingEscape = 4096

var replayedModes = []int{1049, 1047, 47, 1, 2004, 1000, 1002, 1003, 1006, 25}

type mark struct {
	kind byte
	code int
}

type scanner struct {
	modes   map[int]bool
	pending []byte
	line    []byte
}

func newScanner() *scanner {
	return &scanner{modes: map[int]bool{}}
}

func (s *scanner) feed(chunk []byte) []mark {
	p := chunk
	if len(s.pending) > 0 {
		p = append(s.pending, chunk...)
		s.pending = nil
	}

	var marks []mark
	for i := 0; i < len(p); {
		if p[i] != 0x1b {
			s.trackLine(p[i])
			i++
			continue
		}

		n, m, complete := s.escape(p[i:])
		if !complete {
			if len(p)-i <= maxPendingEscape {
				s.pending = bytes.Clone(p[i:])
			}
			break
		}
		if m.kind != 0 {
			marks = append(marks, m)
		}
		i += n
	}

	return marks
}

func (s *scanner) replay() []byte {
	var out []byte
	for _, mode := range replayedModes {
		on, seen := s.modes[mode]
		if !seen {
			continue
		}
		suffix := byte('l')
		if on {
			suffix = 'h'
		}
		out = append(out, "\x1b[?"+strconv.Itoa(mode)...)
		out = append(out, suffix)
	}

	return out
}

func (s *scanner) altScreen() bool {
	return s.modes[1049] || s.modes[1047] || s.modes[47]
}

func (s *scanner) lastLine() []byte {
	return s.line
}

func (s *scanner) trackLine(b byte) {
	switch {
	case b == '\n' || b == '\r':
		s.line = s.line[:0]
	case b == '\b' && len(s.line) > 0:
		s.line = s.line[:len(s.line)-1]
	case b >= 0x20 || b == '\t':
		if len(s.line) < 512 {
			s.line = append(s.line, b)
		}
	}
}

func (s *scanner) escape(p []byte) (int, mark, bool) {
	if len(p) < 2 {
		return 0, mark{}, false
	}

	switch p[1] {
	case '[':
		return s.csi(p)
	case ']':
		return osc(p)
	default:
		return 2, mark{}, true
	}
}

func (s *scanner) csi(p []byte) (int, mark, bool) {
	for i := 2; i < len(p); i++ {
		b := p[i]
		if b < 0x40 || b > 0x7e {
			continue
		}

		params := p[2:i]
		switch {
		case (b == 'h' || b == 'l') && len(params) > 0 && params[0] == '?':
			for field := range bytes.SplitSeq(params[1:], []byte{';'}) {
				if mode, err := strconv.Atoi(string(field)); err == nil && slices.Contains(replayedModes, mode) {
					s.modes[mode] = b == 'h'
				}
			}
		case b == 'c' && (len(params) == 0 || string(params) == "0"):
			return i + 1, mark{kind: 'q'}, true
		}

		return i + 1, mark{}, true
	}

	return 0, mark{}, false
}

func osc(p []byte) (int, mark, bool) {
	for i := 2; i < len(p); i++ {
		end := 0
		switch {
		case p[i] == 0x07:
			end = i + 1
		case p[i] == 0x1b && i+1 < len(p) && p[i+1] == '\\':
			end = i + 2
		case p[i] == 0x1b && i+1 == len(p):
			return 0, mark{}, false
		}
		if end == 0 {
			continue
		}

		return end, osc133(p[2:i]), true
	}

	return 0, mark{}, false
}

func osc133(body []byte) mark {
	rest, ok := bytes.CutPrefix(body, []byte("133;"))
	if !ok || len(rest) == 0 {
		return mark{}
	}

	m := mark{kind: rest[0]}
	if m.kind == 'D' {
		if fields := bytes.Split(rest, []byte{';'}); len(fields) > 1 {
			m.code, _ = strconv.Atoi(string(fields[1]))
		}
	}

	return m
}

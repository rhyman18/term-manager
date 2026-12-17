//go:build darwin || linux

package terminals

import (
	"slices"
	"testing"
)

func TestScannerFindsPromptMarks(t *testing.T) {
	tests := []struct {
		name   string
		chunks []string
		want   []mark
	}{
		{"bel", []string{"\x1b]133;A\a$ "}, []mark{{kind: 'A'}}},
		{"st", []string{"\x1b]133;C\x1b\\"}, []mark{{kind: 'C'}}},
		{"exit code", []string{"\x1b]133;D;1\a"}, []mark{{kind: 'D', code: 1}}},
		{"params", []string{"\x1b]133;A;click_events=1\a"}, []mark{{kind: 'A'}}},
		{"split", []string{"out\x1b]13", "3;D;12", "7\a\x1b]133;A\a"}, []mark{{kind: 'D', code: 127}, {kind: 'A'}}},
		{"split st", []string{"\x1b]133;C\x1b", "\\"}, []mark{{kind: 'C'}}},
		{"other osc", []string{"\x1b]0;title\a"}, nil},
		{"da1", []string{"\x1b[c", "\x1b[0c", "\x1b[>c"}, []mark{{kind: 'q'}, {kind: 'q'}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newScanner()
			var got []mark
			for _, chunk := range tt.chunks {
				got = append(got, s.feed([]byte(chunk))...)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("marks = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScannerReplaysTheModesThatAreSet(t *testing.T) {
	s := newScanner()
	s.feed([]byte("\x1b[?1049h\x1b[?1;2004h\x1b[?25l\x1b[?2004"))
	s.feed([]byte("l\x1b[?9999h"))

	if !s.altScreen() {
		t.Fatal("alt screen not tracked")
	}
	if got := string(s.replay()); got != "\x1b[?1049h\x1b[?1h\x1b[?2004l\x1b[?25l" {
		t.Fatalf("replay = %q", got)
	}

	s.feed([]byte("\x1b[?1049l"))
	if s.altScreen() {
		t.Fatal("alt screen still on")
	}
}

func TestScannerTracksTheLastLine(t *testing.T) {
	s := newScanner()
	s.feed([]byte("first\r\n\x1b[1m[sudo] password for me:\x1b[0m "))

	if got := string(s.lastLine()); got != "[sudo] password for me: " {
		t.Fatalf("last line = %q", got)
	}
}

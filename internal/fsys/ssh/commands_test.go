package ssh

import (
	"errors"
	"strings"
	"testing"
)

func TestCanAsk(t *testing.T) {
	for version, want := range map[string]bool{
		"OpenSSH_for_Windows_8.1p1, LibreSSL 3.0.2\r\n": false, "OpenSSH_for_Windows_8.6p1, LibreSSL 3.4.3": true,
		"OpenSSH_for_Windows_9.5p1, LibreSSL 3.8.2": true, "OpenSSH_10.2p1 Ubuntu-2ubuntu3.8, OpenSSL 3.5.5": true,
		"OpenSSH_7.9p1, OpenSSL 1.1.1": false, "OpenSSH_8.4p1": true, "something else": true, "": true,
	} {
		if canAsk(version) != want {
			t.Errorf("%q: %v", version, !want)
		}
	}
}

// TestWordsInAStream cuts a stream at every place.
func TestWordsInAStream(t *testing.T) {
	const stream = "aMARMARK over 3\nbMARK\nMARK begin\ncMARK over 4\n"
	for size := 1; size <= len(stream); size++ {
		var before, after strings.Builder
		w := newWords("MARK", &before)
		w.begin(&after)
		for rest := stream; rest != ""; {
			n := min(size, len(rest))
			if got, err := w.Write([]byte(rest[:n])); got != n || err != nil {
				t.Fatal(got, err)
			}
			rest = rest[n:]
		}
		if word := <-w.heard; word != "over 3" || len(w.heard) > 0 {
			t.Errorf("parts of %d: word %q and %d more", size, word, len(w.heard))
		}
		if before.String() != "aMARbMARK\n" || after.String() != "cMARK over 4\n" {
			t.Errorf("parts of %d: %q, then %q", size, before.String(), after.String())
		}
	}
}

type refusing struct{}

var errFull = errors.New("full")

func (refusing) Write([]byte) (int, error) { return 0, errFull }

func TestWordsForAWriterThatFails(t *testing.T) {
	w, broken := newWords("MARK", nil), make(chan error, 1)
	w.pass(refusing{}, broken)
	for range 2 {
		if _, err := w.Write([]byte("text MARK over 0\n")); err != nil {
			t.Error(err)
		}
	}
	if err := <-broken; err != errFull || len(w.heard) != 2 {
		t.Errorf("error %v and %d words", err, len(w.heard))
	}
}

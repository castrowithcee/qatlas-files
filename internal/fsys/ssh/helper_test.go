package ssh

import (
	"bytes"
	"strings"
	"testing"
)

// keeper holds on to what is written to it, without a copy.
type keeper struct {
	given [][]byte
	text  bytes.Buffer
}

func (k *keeper) Write(p []byte) (int, error) {
	k.given = append(k.given, p)
	return k.text.Write(p)
}

func (k *keeper) wiped() bool {
	for _, p := range k.given {
		if len(bytes.Trim(p, "\x00")) > 0 {
			return false
		}
	}
	return len(k.given) > 0
}

func TestAnswerArrivesAndLeavesNothing(t *testing.T) {
	for _, text := range []string{"", "pa ss'w\"örd\\", strings.Repeat("x", maxMessage)} {
		var sent, line keeper
		if err := sendAnswer(&sent, []byte(text)); err != nil || !sent.wiped() {
			t.Errorf("sending %d bytes: %v, overwritten %v", len(text), err, sent.wiped())
		}
		if err := passAnswer(&sent.text, &line); err != nil || line.text.String() != text+"\n" || !line.wiped() {
			t.Errorf("passing %d bytes on: %v, got %d, overwritten %v", len(text), err, line.text.Len(), line.wiped())
		}
	}
}

func TestAnswerThatIsNone(t *testing.T) {
	for _, sent := range []string{"", "\x00\x00", "\x00\x00\x00\x05abc", "\xff\xff\xff\xffabc"} {
		var line keeper
		if err := passAnswer(strings.NewReader(sent), &line); err == nil || line.text.Len() > 0 {
			t.Errorf("%q: error %v, got %q", sent, err, line.text.String())
		}
	}
}

// TestAnswerOfAnEarlierProgram is the case of an update under a running qfiles.
func TestAnswerOfAnEarlierProgram(t *testing.T) {
	var line keeper
	if err := passAnswer(strings.NewReader(`{"Text":"pa ss\"w"}`+"\n"), &line); err != nil || line.text.String() != "pa ss\"w\n" {
		t.Errorf("got %q, %v", line.text.String(), err)
	}
}

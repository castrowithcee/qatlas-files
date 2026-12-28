package hosts

import (
	"context"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Limits for a question, which a host can write.
const (
	maxLines = 40
	maxLine  = 400
)

// ask is the ssh.Asker of the interface.
func (l *link) ask(ctx context.Context, q ssh.Question) ([]byte, error) {
	return l.shell.AskSecret(ctx, l.prompt(q))
}

// prompt always names the host of the connection, because the words of ssh may be about a host on the way there or
// come from the host itself.
func (l *link) prompt(q ssh.Question) tui.Prompt {
	text := l.shell.Text()
	lines := cut(q.Text)
	last := lines[len(lines)-1]
	about := text.Lookup(textAbout, q.Host)
	switch q.Kind {
	case ssh.Trust:
		return tui.Prompt{Screen: "hosts/trust", Title: textTrustTitle, Question: text.Lookup(textTrustAsk), Consequence: text.Lookup(textTrustThen),
			// The last line is the question ssh would ask itself.
			Details: append([]string{about}, lines[:len(lines)-1]...), Yes: textTrustYes}
	case ssh.Confirm:
		return tui.Prompt{Screen: "hosts/confirm", Title: textAskTitle, Question: last, Consequence: about, Details: lines[:len(lines)-1]}
	case ssh.Notice:
		return tui.Prompt{Screen: "hosts/notice", Title: textAskTitle, Question: text.Lookup(textNotice), Details: append(lines, about), Notice: true}
	}
	details := lines[:len(lines)-1]
	if q.Again {
		details = append(details, text.Lookup(textWrong))
	}
	if q.More {
		l.often.Do(func() { details = append(details, text.Lookup(textOften)) })
	}
	return tui.Prompt{Screen: "hosts/login", Title: textAskTitle, Question: last, Secret: true, Details: append(details, about, text.Lookup(textKept))}
}

// cut returns the lines of text, at least one, within the limits.
func cut(text string) []string {
	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		// The end says what is wanted.
		lines = lines[len(lines)-maxLines:]
	}
	for i, line := range lines {
		if runes := []rune(line); len(runes) > maxLine {
			lines[i] = string(runes[:maxLine]) + "…"
		}
	}
	if strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines[len(lines)-1] = "ssh:"
	}
	return lines
}

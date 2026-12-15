package tui

import (
	"context"
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Choice is one of several answers to a question.
type Choice struct {
	// Action is a key of kit.LevelConfirm that the area brings.
	Action kit.ActionID
	Label  kit.TextID
	// Danger marks the one answer that destroys something.
	Danger bool
}

// AskChoice is Ask for a Prompt with Choices. all says that the person wants the same for every further question of
// this kind.
func (s *Shell) AskChoice(ctx context.Context, p Prompt) (choice kit.ActionID, all bool, err error) {
	a, err := s.await(ctx, p)
	return a.choice, a.all, err
}

func (p Prompt) choices(spec *kit.DialogSpec, no kit.Answer) {
	for _, c := range p.Choices {
		spec.Answers = append(spec.Answers, kit.Answer{Action: c.Action, Label: c.Label})
		if c.Danger {
			spec.Danger = c.Action
		}
	}
	if !p.Single {
		spec.Answers = append(spec.Answers, kit.Answer{Action: ActForAll, Label: textOnlyThis})
	}
	spec.Answers = append(spec.Answers, no)
}

func (p Prompt) offers(id kit.ActionID) bool {
	return slices.ContainsFunc(p.Choices, func(c Choice) bool { return c.Action == id })
}

// turnAll switches between an answer for this question and one for all of its kind.
func (a *ask) turnAll(s *Shell) {
	if len(a.prompt.Choices) == 0 || a.prompt.Single {
		return
	}
	a.all = !a.all
	spec := a.prompt.spec()
	if a.all {
		for i := range spec.Answers {
			if spec.Answers[i].Action == ActForAll {
				spec.Answers[i].Label = textForAll
			}
		}
	}
	if d, err := kit.NewDialog(spec, s.keys, s.text); err == nil {
		a.dialog = d
	}
}

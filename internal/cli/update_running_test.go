package cli

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
)

// TestUpdateOfTheRunningProgram updates the program that runs, which Windows does not let anybody replace or delete.
func TestUpdateOfTheRunningProgram(t *testing.T) {
	signer := releasetest.NewSigner(t)
	p := install(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.1", "v0.1.0")
	// A snippet that takes long keeps the first program running under its short name.
	long := exec.Command(p.file("qsn"))
	long.Env = append(slices.Clone(p.env), staysEnv+"=1")
	input, err := long.StdinPipe()
	if err == nil {
		err = long.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	ended := false
	end := func() {
		if !ended {
			ended = true
			_ = input.Close()
			if err := long.Wait(); err != nil {
				t.Error("the long snippet:", err)
			}
		}
	}
	defer end()

	p.must("update", "--yes")
	p.is("v0.1.1")
	p.must("update", "--version", "v0.1.0", "--yes")
	p.is("v0.1.0")
	p.must("update", "--version", "v0.2.0-rc.1", "--yes")
	p.is("v0.2.0-rc.1")
	end()
	p.tidy()
	p.is("v0.2.0-rc.1")
}

func TestFailedTransitionPutsTheRunningProgramBack(t *testing.T) {
	signer := releasetest.NewSigner(t)
	p := install(t, "v0.1.0", signer, signer, "v0.1.1", "v0.1.0")
	works := p.env
	p.env = append(slices.Clone(works), failsEnv+"=v0.1.1")
	if code, said := p.run("qfiles", "update", "--yes"); code == 0 || !strings.Contains(said, "boom") {
		t.Fatalf("code %d, %s", code, said)
	}
	p.is("v0.1.0")
	p.tidy()
	p.is("v0.1.0")
	p.env = works
	p.must("update", "--yes")
	p.is("v0.1.1")
}

func TestRunningProgramRefusesUntrustedSignature(t *testing.T) {
	p := install(t, "v0.1.0", releasetest.NewSigner(t), releasetest.NewSigner(t), "v0.1.1")
	if code, said := p.run("qfiles", "update", "--yes"); code == 0 || !strings.Contains(said, "not trusted") {
		t.Fatalf("code %d, %s", code, said)
	}
	p.is("v0.1.0")
	p.tidy()
}

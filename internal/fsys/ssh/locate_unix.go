//go:build unix

package ssh

import "os/exec"

// locate returns the path of program.
func locate(program string) (string, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return "", ErrNoProgram
	}
	return path, nil
}

// Package e2e holds the scenario: it drives the built qfiles at a pseudo-terminal, also against SSH hosts in
// containers. It runs through e2e/run.sh; without the program to test, go test only checks the register and the
// path list. A section is a function in a file of its own, a line in the register and its paths in paths.txt.
package e2e

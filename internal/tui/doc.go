// Package tui is the frame of the terminal interface, the main way to use qfiles. It holds the tabs, the actions,
// the prompts and the settings of the screen, and knows no area. Each area is a package below this one that returns
// an Area; main hands them to Run. No package of the interface reaches a file or a command of a host itself.
package tui

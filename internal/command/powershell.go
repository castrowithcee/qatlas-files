package command

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ErrTooMany means that the values are longer than Windows hands over to a program.
var ErrTooMany = errors.New("too many entries for one command of PowerShell")

// maxEnv is the longest entry of the environment on Windows, without the zero at its end.
const maxEnv = 32766

// scriptEnv carries the script. Windows PowerShell writes errors as XML for a script that comes with -EncodedCommand.
const scriptEnv = "QFILES_SCRIPT"

// prepare keeps the script from the programs it starts and makes them and PowerShell write UTF-8 instead of the code
// page of the console. Windows PowerShell does not start in a folder with brackets in its name, so it goes there.
const prepare = "[Environment]::SetEnvironmentVariable('" + scriptEnv + "', $null)\n" +
	"Set-Location -LiteralPath ([Environment]::CurrentDirectory)\n" +
	"$OutputEncoding=[Console]::OutputEncoding=New-Object Text.UTF8Encoding $false\n"

// guard refuses what would read a value as more than a text. A script of cmd.exe gets its arguments as a line, in which
// & starts a command. %PATTERN% stands for more of it. It replaces the command that was found, because PowerShell
// drops an error of the handler itself. $snippet_a are the values, see snippets.PowerShell.
const guard = `$ExecutionContext.InvokeCommand.PostCommandLookupAction = { param($name, $found)
$c = $found.Command
if ($c.CommandType -eq 'Alias') { $c = $c.ResolvedCommand }
if ($c.CommandType -eq 'Application' -and $c.Path -match '\.(cmd|bat)$|\\cmd\.exe$' -and $snippet_a -match '[&|<>^%"\r\n]') {
$found.CommandScriptBlock = { throw 'qfiles: cmd.exe would take a part of a name for a command, so this did not run.' } }
%PATTERN%}
`

// literalGuard belongs to guard where the line does not say -LiteralPath: a cmdlet takes a path with brackets for a
// pattern then, and Remove-Item would delete other files.
const literalGuard = `if ($c.CommandType -eq 'Cmdlet' -and $snippet_a -match '[\[\]]' -and $c.Parameters.ContainsKey('LiteralPath')) {
$found.CommandScriptBlock = { throw 'qfiles: a name holds brackets, which this cmdlet takes for a pattern. Write -LiteralPath before the entry.' } }
`

var literal = regexp.MustCompile(`(?i)-(lit|lp\b|pspath)`)

// exitCode ends with the code of the program that failed, where PowerShell by itself knows only 1.
const exitCode = "\nif (-not $?) { if ($LASTEXITCODE) { exit $LASTEXITCODE }; exit 1 }"

// PowerShell makes the call out of what snippets.PowerShell returns, for a host that runs Windows. No value is a part of
// the command line or of the script.
func PowerShell(args, env []string) ([]string, error) {
	last := len(args) - 1
	script, err := decode(args[last])
	if err != nil {
		return nil, err
	}
	pattern := literalGuard
	if literal.MatchString(script) {
		pattern = ""
	}
	script = prepare + strings.Replace(guard, "%PATTERN%", pattern, 1) + strings.ReplaceAll(script, "\x00", "") + exitCode
	call := append([]string{"env"}, env...)
	call = append(call, scriptEnv+"="+script)
	if slices.ContainsFunc(call, func(e string) bool { return len(e) > maxEnv }) {
		return nil, ErrTooMany
	}
	call = append(append(call, fsys.PowerShell), args[:last-1]...)
	return append(call, "-Command", "Invoke-Expression $env:"+scriptEnv), nil
}

// decode reads what -EncodedCommand takes, base64 of UTF-16.
func decode(s string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	units := make([]uint16, len(raw)/2)
	if _, err := binary.Decode(raw, binary.LittleEndian, units); err != nil {
		return "", err
	}
	return string(utf16.Decode(units)), nil
}

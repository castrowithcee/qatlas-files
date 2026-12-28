package command

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ErrTooMany means that the values are longer than Windows hands over to a program.
var ErrTooMany = errors.New("too many entries for one command of PowerShell")

// maxEnv is the longest entry of the environment on Windows, without the zero at its end.
const maxEnv = 32766

// scriptEnv carries the script. Windows PowerShell writes errors as XML for a script that comes with -EncodedCommand.
const scriptEnv = "QFILES_SCRIPT"

// lineEnv carries the line a person confirmed, apart from the script, to be parsed on its own.
const lineEnv = "QFILES_LINE"

// enter keeps the script from the programs it starts. Windows PowerShell does not start in a folder with brackets in its
// name, so it goes there.
const enter = "[Environment]::SetEnvironmentVariable('" + scriptEnv + "', $null)\n" +
	"Set-Location -LiteralPath ([Environment]::CurrentDirectory)\n"

// utf8Out makes PowerShell and its programs write UTF-8 instead of the code page of the console. It is not for a console
// the person goes on to use, since that would keep the change.
const utf8Out = "$OutputEncoding=[Console]::OutputEncoding=New-Object Text.UTF8Encoding $false\n"

// literals gathers the values of a confirmed line for guard: there they are literals of the line. The name of a command
// is none of them.
const literals = `$snippet_a = @([Management.Automation.Language.Parser]::ParseInput($env:QFILES_LINE, [ref]$null, [ref]$null).FindAll({ param($n)
$n -is [Management.Automation.Language.StringConstantExpressionAst] -and
-not ($n.Parent -is [Management.Automation.Language.CommandAst] -and $n.Parent.CommandElements[0] -eq $n) }, $true) | ForEach-Object { $_.Value })
[Environment]::SetEnvironmentVariable('QFILES_LINE', $null)
`

// guard refuses what would read a value as more than a text. A script of cmd.exe gets its arguments as a line, in which
// & starts a command. Windows PowerShell and PowerShell before 7.3 do not escape a quote for a program, nor a backslash
// at the end of a value with a space, so that one value arrives as several; so do scripts of Windows Script Host later.
// %PATTERN% stands for more of it. It replaces the command that was found, because PowerShell drops an error of the
// handler itself. $snippet_a are the values, see snippets.PowerShell. It calls no command, which would call it again.
const guard = `$ExecutionContext.InvokeCommand.PostCommandLookupAction = { param($name, $found)
$c = $found.Command
if ($c.CommandType -eq 'Alias') { $c = $c.ResolvedCommand }
if ($c.CommandType -eq 'Application' -and $c.Path -match '\.(cmd|bat)$|\\cmd\.exe$' -and $snippet_a -match '[&|<>^%"\r\n]') {
$found.CommandScriptBlock = { throw 'qfiles: cmd.exe would take a part of a name for a command, so this did not run.' } }
$v = $PSVersionTable.PSVersion
$old = $v.Major -lt 7 -or ($v.Major -eq 7 -and $v.Minor -lt 3) -or $PSNativeCommandArgumentPassing -eq 'Legacy'
if ($c.CommandType -eq 'Application' -and ($old -or $c.Path -match '\\[cw]script\.exe$|\.(js|vbs|wsf)$') -and
$snippet_a -match '"|^(?=[\s\S]*\s)[\s\S]*\\$') {
$found.CommandScriptBlock = { throw 'qfiles: this PowerShell would take a value with a quote or an ending backslash for several arguments, so this did not run.' } }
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

// PowerShellSnippet makes the call of a command for PowerShell with its values, whose List holds the entries as Windows
// writes them. Entries the command does not ask for could only stand in its way.
func PowerShellSnippet(command string, v snippets.Values) ([]string, error) {
	if _, asks, _ := snippets.PlaceholdersFor(snippets.ShellPowerShell, command); !asks {
		v.List = nil
	}
	// On a line of its own, so that an error of PowerShell shows nothing else.
	args, env, err := snippets.PowerShell("\n"+command, v)
	if err != nil {
		return nil, err
	}
	return PowerShell(args, env)
}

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
	script = enter + utf8Out + strings.Replace(guard, "%PATTERN%", pattern, 1) + strings.ReplaceAll(script, "\x00", "") + exitCode
	return invoke(env, script, args[:last-1])
}

// PowerShellLine makes the call of a line a person saw whole and confirmed, to run at their terminal. The values stand in
// it as the person saw them, and no entries do.
func PowerShellLine(line string) ([]string, error) {
	script := literals + enter + strings.Replace(guard, "%PATTERN%", "", 1) + line + exitCode
	return invoke([]string{lineEnv + "=" + line}, script, []string{"-NoLogo", "-NoProfile"})
}

// invoke is the call of PowerShell with options that runs script, which comes in the environment beside env.
func invoke(env []string, script string, options []string) ([]string, error) {
	call := append([]string{"env"}, env...)
	call = append(call, scriptEnv+"="+script)
	if slices.ContainsFunc(call, func(e string) bool { return len(e) > maxEnv }) {
		return nil, ErrTooMany
	}
	call = append(append(call, fsys.PowerShell), options...)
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

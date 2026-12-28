# Runs qfiles and goes to the folder that was open last.
function qfiles {
	$program = @(Get-Command -Name qfiles -CommandType Application)[0].Path
	$file = [IO.Path]::GetTempFileName()
	$before = $env:QFILES_CD_FILE
	$env:QFILES_CD_FILE = $file
	try {
		& $program @args
	} finally {
		$env:QFILES_CD_FILE = $before
		$dir = [IO.File]::ReadAllText($file)
		Remove-Item -LiteralPath $file -Force
		# A path is never read as an expression or a pattern.
		if ($dir -and $dir -cne $PWD.ProviderPath) {
			Set-Location -LiteralPath $dir
		}
	}
}

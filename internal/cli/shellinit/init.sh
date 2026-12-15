# Runs qfiles and goes to the folder that was open last.
qfiles() {
	local file dir code
	file=$(command mktemp) || { command qfiles "$@"; return; }
	QFILES_CD_FILE=$file command qfiles "$@"
	code=$?
	# The x keeps a line break at the end of the name.
	dir=$(command cat -- "$file"; printf x)
	dir=${dir%x}
	command rm -f -- "$file"
	if [ -n "$dir" ] && [ "$dir" != "$PWD" ]; then
		builtin cd -- "$dir" || return
	fi
	return "$code"
}

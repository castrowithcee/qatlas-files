# Runs qfiles and goes to the folder that was open last.
function qfiles
    set -l file (command mktemp)
    or begin
        command qfiles $argv
        return
    end
    env QFILES_CD_FILE=$file qfiles $argv
    set -l code $status
    set -l dir
    read -lz dir <$file
    command rm -f $file
    if test -n "$dir"; and test "$dir" != "$PWD"
        cd $dir
        or return
    end
    return $code
end

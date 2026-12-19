package wire

import (
	"io/fs"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// call names what a request asks for.
type call uint8

const (
	callHome call = iota + 1
	callList
	callNext
	callStat
	callLstat
	callReadLink
	callOpen
	callRead
	callFileStat
	callClose
	callSpace
	callSecurity
	callIdentity
	callAccounts
	callCreate
	callReplace
	callRename
	callRenameOver
	callRemove
	callMkdir
	callSymlink
	callChmod
	callChown
	callSetModTime
	callSetSecurity
)

// begin is the body of kindBegin.
type begin struct {
	// Limit is after what time the server ends by itself, see Serve, 0 for as long as the connection lasts.
	Limit time.Duration
}

// ready is the body of kindReady.
type ready struct {
	// Can has a bit for every fsys.Capability.
	Can uint64
}

// request is the body of kindCall. Each call uses the fields it needs.
type request struct {
	Call call
	Path string
	// To is the new path, or the target of a link.
	To      string
	Mode    fs.FileMode
	UID     int
	GID     int
	Time    time.Time
	Version fsys.Version
	Was     fsys.Security
	Now     fsys.Security
	Asked   []string
	// Handle is an open file or directory.
	Handle uint64
	Offset int64
	Size   int64
}

// reply is the body of kindReply.
type reply struct {
	Failure failure
	// End says that there is nothing after what came.
	End      bool
	Text     string
	Handle   uint64
	Info     fsys.Info
	Infos    []fsys.Info
	Space    fsys.Space
	Security fsys.Security
	Identity fsys.Identity
	Accounts []fsys.Account
	Data     []byte
}

// want is the body of kindWant. A content that comes only in order takes no notice of Offset.
type want struct{ Offset, Size int64 }

// block is the body of kindBlock.
type block struct {
	Data []byte
	// End says that the content ends with Data, and Failed that it cannot be read.
	End, Failed bool
}

// nothing is the body of kindCancel.
type nothing struct{}

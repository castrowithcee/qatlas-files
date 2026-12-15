// Package fsys is the only way to the files and commands of a host. Every other package names a place as host
// and path and does not know whether the way there is local, over SSH or with sudo.
//
// FS is the contract of every way; package fsystest checks it. What a way cannot do, it reports through Can.
//
// Names and paths are bytes: they may hold a line break or invalid UTF-8, so quote them before showing them.
package fsys

package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

// manifestSource is what qfiles.exe carries so that Windows takes no file beside it for its manifest, which could name
// other libraries. It only says what holds without one as well: that qfiles starts with the rights of whoever starts it.
const manifestSource = "windows.manifest"

// manifestObjects hold it in the form that the linker of Go puts into the program by itself, because of their names.
var manifestObjects = map[string]struct{ machine, relocation uint16 }{
	// The relocation is the place in the program counted from its start, as each machine numbers it.
	"manifest_windows_amd64.syso": {pe.IMAGE_FILE_MACHINE_AMD64, 3},
	"manifest_windows_arm64.syso": {pe.IMAGE_FILE_MACHINE_ARM64, 2},
}

// TestManifest makes the objects from their source. With -update it writes them.
func TestManifest(t *testing.T) {
	source, err := os.ReadFile(manifestSource)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range manifestObjects {
		want := resourceObject(c.machine, c.relocation, source)
		if *updateSize {
			if err := os.WriteFile(name, want, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s does not come from %s, %v; run `just manifest-update`", name, manifestSource, err)
		}
		f, err := pe.NewFile(bytes.NewReader(got))
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Sections) != 1 || f.Sections[0].Name != ".rsrc" || f.Machine != c.machine {
			t.Errorf("%s holds %+v", name, f.Sections)
		}
	}
	if !strings.Contains(string(source), `level="asInvoker"`) {
		t.Error("qfiles must not ask for more rights when it starts")
	}
}

// resourceObject is an object file with one resource: the manifest of a program, which is number 1 of type 24.
func resourceObject(machine, relocation uint16, manifest []byte) []byte {
	const (
		headSize, sectionSize = 20, 40
		// Three folders with one entry each lead to the data: type, name and language.
		folderSize = 16 + 8
		leafAt     = 3 * folderSize
		dataAt     = leafAt + 16
	)
	var data []byte
	u16 := func(v ...uint16) {
		for _, n := range v {
			data = binary.LittleEndian.AppendUint16(data, n)
		}
	}
	u32 := func(v ...uint32) {
		for _, n := range v {
			data = binary.LittleEndian.AppendUint32(data, n)
		}
	}
	name := func(s string) { data = append(data, s+strings.Repeat("\x00", 8-len(s))...) }

	padded := (len(manifest) + 7) &^ 7
	size := uint32(dataAt + padded)
	u16(machine, 1)
	u32(0, headSize+sectionSize+size+10, 1) // no time, the only symbol behind the relocation
	u16(0, 0)
	name(".rsrc")
	u32(0, 0, size, headSize+sectionSize, headSize+sectionSize+size, 0)
	u16(1, 0)
	u32(pe.IMAGE_SCN_CNT_INITIALIZED_DATA | pe.IMAGE_SCN_MEM_READ)

	const below = 1 << 31 // the entry leads to another folder
	for _, entry := range [][2]uint32{{24, below | folderSize}, {1, below | 2*folderSize}, {1033, leafAt}} {
		u32(0, 0, 0)
		u16(0, 1)
		u32(entry[0], entry[1])
	}
	u32(dataAt, uint32(len(manifest)), 0, 0)
	data = append(data, manifest...)
	data = append(data, make([]byte, padded-len(manifest))...)

	u32(leafAt, 0)
	u16(relocation)
	name(".rsrc")
	u32(0)
	u16(1, 0)
	data = append(data, 3, 0) // a name for this file alone
	u32(4)                    // the size of the list of long names, which is empty
	return data
}

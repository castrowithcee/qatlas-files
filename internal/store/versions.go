package store

import (
	"os"
	"path/filepath"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// Formats names every file this qfiles keeps in its folder, relative to it with slashes, with the version of its format.
func Formats() map[string]int {
	return map[string]int{
		"config.yaml":          configFormat.version(),
		"favorites.yaml":       favoritesFormat.version(),
		"projects.yaml":        projectsFormat.version(),
		"tabs.yaml":            tabsFormat.version(),
		"local/tui.yaml":       appearanceFormat.version(),
		"local/folders.yaml":   folderViewFormat.version(),
		"local/suggested.yaml": projectsFormat.version(),
		"local/keys.yaml":      keysFormat.version(),
		"local/accounts.yaml":  accountsFormat.version(),
		"local/updates.yaml":   updatesFormat.version(),
	}
}

// Stored returns the version of the format that each file in the folder dir holds now, by the names of Formats. A
// missing file and one whose version cannot be read are left out: qfiles reports the latter when it reads it.
func Stored(dir string) map[string]int {
	out := map[string]int{}
	for name := range Formats() {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		if v, ok := versionOf(data); ok {
			out[name] = v
		}
	}
	return out
}

// versionOf reads the version of a file; one without a key has version 1.
func versionOf(data []byte) (int, bool) {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil {
		return 0, false
	}
	if len(doc.Content) == 0 {
		return 1, true
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return 0, false
	}
	i := keyIndex(doc.Content[0], "version")
	if i < 0 {
		return 1, true
	}
	n, err := strconv.Atoi(doc.Content[0].Content[i+1].Value)
	return n, err == nil && n >= 1
}

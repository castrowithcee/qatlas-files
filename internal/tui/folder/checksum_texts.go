package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textChecksum        kit.TextID = "folder.checksum"
	textExplainChecksum kit.TextID = "folder.explain.checksum"
	textChecksumTitle   kit.TextID = "folder.job.checksum"
	textChecksumsTitle  kit.TextID = "folder.checksums"
	textChecksumsOf     kit.TextID = "folder.checksums.of"
	textChecksumsCopy   kit.TextID = "folder.checksums.copy"
	textOnlyFiles       kit.TextID = "folder.checksum.files"
	textSumChanged      kit.TextID = "folder.checksum.changed"
)

func checksumEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textChecksum:        "checksum",
		textExplainChecksum: "Computes the SHA-256 checksums of the selected files, or of the marked one.",
		textChecksumTitle:   "checksum of %s",
		textChecksumsTitle:  "SHA-256 checksums",
		textChecksumsOf:     "Files: %d, on %s",
		textChecksumsCopy:   "Copying puts the checksums on the clipboard.",
		textOnlyFiles:       "Only files have a checksum.",
		textSumChanged:      "The file changed meanwhile, so there is no checksum.",
	}
}

func checksumGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textChecksum:        "Prüfsumme",
		textExplainChecksum: "Berechnet die SHA-256-Prüfsummen der ausgewählten Dateien oder der markierten.",
		textChecksumTitle:   "Prüfsumme von %s",
		textChecksumsTitle:  "SHA-256-Prüfsummen",
		textChecksumsOf:     "Dateien: %d, auf %s",
		textChecksumsCopy:   "Kopieren legt die Prüfsummen in die Zwischenablage.",
		textOnlyFiles:       "Nur Dateien haben eine Prüfsumme.",
		textSumChanged:      "Die Datei hat sich währenddessen geändert, deshalb gibt es keine Prüfsumme.",
	}
}

package commands

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textOutput       kit.TextID = "commands.output"
	textShell        kit.TextID = "commands.shell"
	textExplainShell kit.TextID = "commands.explain.shell"
	textNoShell      kit.TextID = "commands.noshell"
	textRun          kit.TextID = "commands.run"
	textExplainRun   kit.TextID = "commands.explain.run"
	textAgain        kit.TextID = "commands.again"
	textExplainAgain kit.TextID = "commands.explain.again"
	textNoFolder     kit.TextID = "commands.nofolder"
	textStillRuns    kit.TextID = "commands.stillruns"
	textRunTitle     kit.TextID = "commands.run.title"
	textRunYes       kit.TextID = "commands.run.yes"
	textAsk          kit.TextID = "commands.ask"
	textAskNone      kit.TextID = "commands.ask.none"
	textQuoted       kit.TextID = "commands.quoted"
	textStop         kit.TextID = "commands.stop"
	textRuns         kit.TextID = "commands.runs"
	textStopped      kit.TextID = "commands.stopped"
	textEnded        kit.TextID = "commands.ended"
	textNotFound     kit.TextID = "commands.notfound"
)

func texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textOutput: "output", textShell: "shell", textExplainShell: "Opens a shell in this folder on its host. Its end brings you back.",
			textNoShell: "The shell did not start: %s",
			textRun:     "run", textExplainRun: "Runs a command in this folder, also on the selected entries.",
			textAgain: "run again", textExplainAgain: "Runs the same command on the same entries once more.",
			textNoFolder: "This works only in an open folder.", textStillRuns: "The command still runs.",
			textRunTitle: "Run a command", textRunYes: "run",
			textAsk:     "Command in %s. {} stands for the selected entries (%d), each as an argument of its own.",
			textAskNone: "Command in %s.",
			textQuoted:  "Write {} without quotes: qfiles hands over each entry safely by itself.",
			textStop:    "stop", textRuns: "Running…", textStopped: "Stopped.", textEnded: "Ended with code %d.",
			textNotFound: "The host does not know this command, or the folder is gone.",
		},
		i18n.German: {
			textOutput: "Ausgabe", textShell: "Shell", textExplainShell: "Öffnet eine Shell in diesem Ordner auf seinem Host. Ihr Ende führt zurück.",
			textNoShell: "Die Shell ist nicht gestartet: %s",
			textRun:     "Befehl", textExplainRun: "Führt in diesem Ordner einen Befehl aus, auch auf die ausgewählten Einträge.",
			textAgain: "Noch einmal", textExplainAgain: "Führt denselben Befehl noch einmal auf dieselben Einträge aus.",
			textNoFolder: "Das geht nur in einem offenen Ordner.", textStillRuns: "Der Befehl läuft noch.",
			textRunTitle: "Befehl ausführen", textRunYes: "Ausführen",
			textAsk:     "Befehl in %s. {} steht für die ausgewählten Einträge (%d), jeder als eigenes Argument.",
			textAskNone: "Befehl in %s.",
			textQuoted:  "Schreibe {} ohne Anführungszeichen: qfiles übergibt jeden Eintrag von selbst sicher.",
			textStop:    "Abbrechen", textRuns: "Läuft…", textStopped: "Abgebrochen.", textEnded: "Beendet mit Code %d.",
			textNotFound: "Der Host kennt diesen Befehl nicht, oder der Ordner ist weg.",
		},
	}
}

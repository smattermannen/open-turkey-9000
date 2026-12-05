package lock

// term_windows.go — no terminal for the challenge on Windows (§4.6,
// R-LOCK-5; ROADMAP W60 (7)): it is always typed in its own window
// (window_windows.go), also when the command is typed in a console, so the
// console is never switched to raw input. runChallengeRaw is Linux's.

import "errors"

// windowIntro is what the command prints before the window opens.
const windowIntro = "The challenge opens in its own window on your desktop. Type it there."

func isTerminal(int) bool { return false }

func makeRaw(int) (func(), error) {
	return nil, errors.New("the challenge is typed in its window on Windows")
}

func linesPerPageFor(int) int { return defaultPageLines }

func lineWidthFor(int) int { return maxLineWidth }

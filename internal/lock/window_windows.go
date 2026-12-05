package lock

// window_windows.go — the challenge window on Windows, the only place it is
// typed (term_windows.go): a command the service runs (no console of its
// own) asks the session agent of the person who called to open it
// (winagent/challenge_windows.go) and reads back the keys typed there, in
// the same events as the Linux window's. A command run without the service
// on a person's desktop opens the same window itself.

import (
	"errors"
	"io"
	"strings"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winagent"
	"golang.org/x/sys/windows"
)

// ownSession is this process's Windows session; replaced in tests.
var ownSession = func() int {
	var s uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &s) != nil {
		return -1
	}
	return int(s)
}

// Where the window opens; replaced in tests.
var (
	agentChallenge = func(session int, a winagent.ChallengeArgs) (string, error) {
		var events string
		err := winagent.Call(uint32(session), winagent.OpChallenge, a, &events)
		return events, err
	}
	ownChallenge = winagent.RunChallenge
)

func startWindow(pages []string) (io.Reader, func() error, error) {
	a := winagent.ChallengeArgs{Pages: pages, Accuracy: MinAccuracy * 100, Width: maxLineWidth}
	var events string
	var err error
	switch {
	case platform.CallerSession() > 0:
		events, err = agentChallenge(platform.CallerSession(), a)
	case ownSession() > 0: // not the service's (session 0)
		events, err = ownChallenge(a)
	default:
		return nil, nil, errors.New("no desktop of yours to open it on (session 0)")
	}
	if err != nil {
		return nil, nil, err
	}
	return strings.NewReader(events), func() error { return nil }, nil
}

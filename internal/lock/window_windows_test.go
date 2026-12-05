package lock

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/smattermannen/kc9k/internal/winagent"
)

// fakeWindows stands in for the agent's window and this process's own.
func fakeWindows(t *testing.T, session int, agent, own func(winagent.ChallengeArgs) (string, error)) (agentCalls, ownCalls *int) {
	t.Helper()
	oldS, oldA, oldO := ownSession, agentChallenge, ownChallenge
	t.Cleanup(func() { ownSession, agentChallenge, ownChallenge = oldS, oldA, oldO })
	agentCalls, ownCalls = new(int), new(int)
	ownSession = func() int { return session }
	agentChallenge = func(_ int, a winagent.ChallengeArgs) (string, error) { *agentCalls++; return agent(a) }
	ownChallenge = func(a winagent.ChallengeArgs) (string, error) { *ownCalls++; return own(a) }
	return
}

func typedLines(a winagent.ChallengeArgs) (string, error) {
	var b strings.Builder
	at := 1000
	for _, p := range a.Pages {
		for i := 0; i < len(p); i++ {
			fmt.Fprintf(&b, "k %d %d\n", p[i], at)
			at += 100
		}
		fmt.Fprintf(&b, "n %d\n", at)
	}
	return b.String(), nil
}

// TestWinChallengeAlwaysInItsWindow (§4.6, R-LOCK-5; W60 (7)): the
// challenge is typed in its window whatever standard input is, a console
// included; a command run on a person's desktop without the service opens
// it itself; in session 0 with no caller it is refused, never read from
// standard input.
func TestWinChallengeAlwaysInItsWindow(t *testing.T) {
	if isTerminal(int(os.Stdin.Fd())) {
		t.Fatal("a console must not be used for the challenge")
	}
	t.Setenv("KC9K_CALLER_SESSION", "")
	_, own := fakeWindows(t, 1, nil, typedLines)
	if ok, err := RunChallenge(30); err != nil || !ok {
		t.Errorf("typed in the window: %v, %v", ok, err)
	}
	if *own != 1 {
		t.Errorf("window opened %d times in this process, want 1", *own)
	}

	_, own = fakeWindows(t, 1, nil, func(winagent.ChallengeArgs) (string, error) { return "k 97 0\np\n", nil })
	if ok, err := RunChallenge(30); err != nil || ok {
		t.Errorf("a paste in the window passed: %v, %v", ok, err)
	}

	_, own = fakeWindows(t, 0, nil, typedLines)
	if ok, err := RunChallenge(30); err == nil || ok || *own != 0 {
		t.Errorf("session 0, no caller: %v, %v, opened %d", ok, err, *own)
	}

	_, own = fakeWindows(t, 1, nil, func(winagent.ChallengeArgs) (string, error) { return "", errors.New("no desktop") })
	if ok, err := RunChallenge(30); err == nil || ok {
		t.Errorf("a window that didn't open: %v, %v", ok, err)
	}
}

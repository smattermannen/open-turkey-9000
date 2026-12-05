//go:build kc9kci

package blocker

// strict_ci_windows.go — CI's kc9k.exe only (go build -tags kc9kci,
// .github/workflows/windows.yml): strict mode logs the sign-out instead
// of signing out, since the runner's own session runs the job. The real
// sign-out is checked on a Windows VM (ci/windows_vm_test.ps1).

import "log"

func init() {
	signOutSession = func(id uint32) error {
		log.Printf("strict: CI build: session %d not signed out", id)
		return nil
	}
}

package cli

// windows_windows.go — the commands only Windows has (notes/windows.md):
// the service, the session agent, install, uninstall; and the forwarding
// of every other command to the service, as the sudo wrapper does on
// Linux.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/blocker"
	"github.com/smattermannen/kc9k/internal/daemon"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winagent"
	"github.com/smattermannen/kc9k/internal/winsvc"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/svc"
)

// localCommands run in the process that was started, never forwarded.
var localCommands = map[string]bool{
	"service": true, "agent": true, "install": true, "finish-uninstall": true, "watchdog": true,
	"help": true, "--help": true, "-h": true, "completion": true,
}

// forwardIfNeeded hands the command to the service unless this process is
// the service's (LocalSystem), the command runs locally, or KC9K_DB names
// a test database. It reports whether it forwarded, and the exit code.
func forwardIfNeeded() (int, bool) {
	rewordForWindows(rootCmd)
	args := os.Args[1:]
	if platform.Privileged() || os.Getenv("KC9K_DB") != "" {
		return 0, false
	}
	if len(args) == 0 || localCommands[args[0]] {
		return 0, false
	}
	code, err := winsvc.Forward(args)
	if err != nil {
		if errors.Is(err, winsvc.ErrNoService) {
			fmt.Fprintln(os.Stderr, "Error: the Killer Chicken 9000 service is not running (install it with 'kc9k install' from an administrator's console)")
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1, true
	}
	return code, true
}

var serviceCmd = &cobra.Command{
	Use:    "service",
	Short:  "Run as the Windows service (started by Windows)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if ok, err := svc.IsWindowsService(); err != nil || !ok {
			return errors.New("the service is started by Windows ('kc9k install' sets it up)")
		}
		logToFile()
		return svc.Run(winsvc.ServiceName, kc9kService{})
	},
}

// logToFile sends the service's log to ProgramData\kc9k\kc9k.log; a log
// grown past 10 MB starts again, the old one kept as kc9k.log.1.
func logToFile() {
	path := filepath.Join(platform.DataDir, "kc9k.log")
	if info, err := os.Stat(path); err == nil && info.Size() > 10<<20 {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	log.SetOutput(f)
}

// kc9kService is the service: the daemon's cycle, the pipe, the agents.
type kc9kService struct{}

// sleepHook runs the sleep hook beside the service's control loop.
var sleepHook = backgroundHook{name: "the sleep hook"}

func (kc9kService) Execute(args []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	stop := make(chan struct{})
	winagent.Default = winagent.NewManager()
	go winagent.Default.Run(stop)
	go func() {
		if err := winsvc.Serve(stop); err != nil {
			log.Printf("service: commands can't reach the service: %v", err)
		}
	}()
	done := make(chan error, 1)
	go func() { done <- daemon.RunUntil(stop) }()
	program := programStamp()
	check := time.NewTicker(5 * time.Second)
	defer check.Stop()

	const accepts = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPowerEvent
	status <- svc.Status{State: svc.Running, Accepts: accepts}
	log.Println("service: running")
	for {
		select {
		case c := <-requests:
			switch c.Cmd {
			case svc.Interrogate:
				status <- c.CurrentStatus
			case svc.PowerEvent:
				const pbtAPMSuspend = 4
				if c.EventType == pbtAPMSuspend && blocker.SleepHookOn() {
					// The sleep hook (R-MODE-5): the wallpaper default
					// before sleep, beside this loop and bounded (W57):
					// Windows has its answer already, and a hung agent
					// must not hold up stop or the next power event.
					sleepHook.start(sleepHookLimit, func(ctx context.Context) error {
						self, err := os.Executable()
						if err != nil {
							return err
						}
						out, err := exec.CommandContext(ctx, self, "wallpaper", "before-sleep").CombinedOutput()
						if err != nil {
							return fmt.Errorf("before sleep: %w: %s", err, out)
						}
						return nil
					})
				}
			case svc.Stop, svc.Shutdown:
				log.Printf("service: asked to stop (%v)", c.Cmd)
				status <- svc.Status{State: svc.StopPending}
				stopCycle(stop, done, cycleStopLimit)
				return false, 0
			}
		case err := <-done:
			log.Printf("service: the cycle ended: %v", err)
			return false, 1 // a failure: Windows starts the service again
		case <-check.C:
			if now := programStamp(); now != program {
				// An upgrade replaced kc9k.exe: exit as a failure so
				// Windows starts the new one.
				// The running cycle ends first (W57).
				log.Printf("service: kc9k.exe was replaced; restarting")
				status <- svc.Status{State: svc.StopPending}
				stopCycle(stop, done, cycleStopLimit)
				return false, 1
			}
		}
	}
}

// programStamp identifies the installed kc9k.exe's contents (size and
// time), "" if it can't be read.
func programStamp() string {
	info, err := os.Stat(winsvc.ExePath())
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano())
}

var agentCmd = &cobra.Command{
	Use:    "agent",
	Short:  "Run as the session agent (started by the service)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		log.SetOutput(io.Discard)
		return winagent.RunAgent()
	},
}

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install Killer Chicken 9000 and its service (administrator's console)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return winsvc.Install(os.Stdout)
	},
}

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove Killer Chicken 9000 (refused while anything is locked); your data stays",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !platform.Privileged() {
			return errors.New("uninstall runs through the service")
		}
		if err := prepareUninstall(); err != nil {
			return err
		}
		// Strict mode's slower parts (services, Task Scheduler, WMI) are
		// put back beside the cycle; nothing of them may stay behind.
		if err := blocker.WaitStrictUndone(); err != nil {
			return fmt.Errorf("strict mode's protection could not all be taken off yet: %w", err)
		}
		if err := blocker.RemoveTimeRights(); err != nil {
			return fmt.Errorf("people's time rights could not all be given back yet: %w", err)
		}
		if err := blocker.RemoveTaskManagerPolicies(); err != nil {
			return fmt.Errorf("people's Task Manager and Registry Editor could not all be given back yet: %w", err)
		}
		// No-escape off first, or the service's next cycle puts it back on.
		if database, err := openDB(); err == nil {
			err = database.SetSetting(enforce.SettingNoEscape, "off")
			database.Close()
			if err != nil {
				return err
			}
		}
		if err := blocker.PutBootBack(); err != nil {
			return fmt.Errorf("the recovery environment and boot menu could not all be put back yet: %w", err)
		}
		if err := blocker.RemoveWatchdogTask(); err != nil {
			return fmt.Errorf("the layers are removed, but the watchdog task could not be: %w", err)
		}
		blocker.RemoveSafeBoot()
		if err := winsvc.StartFinishUninstall(); err != nil {
			return fmt.Errorf("the layers are removed, but the service and program could not be: %w", err)
		}
		fmt.Println("The service stops and the program is removed in a few seconds. Your data stays in " + platform.DataDir + ".")
		return nil
	},
}

var finishUninstallCmd = &cobra.Command{
	Use:    "finish-uninstall",
	Hidden: true,
	Args:   cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !platform.Privileged() {
			return errors.New("only the service's uninstall runs this")
		}
		pid, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		return winsvc.FinishUninstall(pid)
	},
}

var watchdogCmd = &cobra.Command{
	Use:    "watchdog",
	Short:  "Start the service again if it was stopped (the SYSTEM task runs it every minute)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !platform.Privileged() {
			return errors.New("the watchdog runs as SYSTEM, from its scheduled task")
		}
		return winsvc.InstallService(winsvc.ExePath())
	},
}

func init() {
	// The commands that run outside the service never ask for an access
	// password: they can't read the database (SYSTEM's alone), and decide
	// nothing about blocks. Asking made the session agent, run as the
	// signed-in person, end at once (found by the desktop checks, W27), and
	// a reinstall over the data an uninstall kept fail.
	for name := range localCommands {
		if !slices.Contains(accessExempt, name) {
			accessExempt = append(accessExempt, name)
		}
	}
	// What strict mode and no-escape do on Windows (notes/windows.md W5).
	strictCmd.Short = "Deny administrators what would stop KC9K while a block is locked"
	strictCmd.Long = strings.Replace(strictCmd.Long, strictCmd.Long[:strings.Index(strictCmd.Long, "\n\nStrict mode is off")],
		`With strict mode on, while a block or setting is locked or Frozen Chicken
runs, administrators are denied what would stop Killer Chicken 9000: its
service's registry key, its program folder, the hosts file, the browsers'
policies, Safe Mode's settings, the boot configuration and the recovery
environment's. They are denied the ways to SYSTEM too: no new services
and no changes to services or their registry keys, no tasks or WMI
subscriptions running as SYSTEM, no installers (Windows Installer off),
no backup, restore, debug or take-ownership privileges (running programs
lose them at once, new sign-ins don't get them), and accounts made or
turned on meanwhile are turned off. No virtual machines, WSL, Windows
Sandbox or containers. Programs in your own folders, temporary folders or
on USB drives don't start, and those running are closed (exempt folders
excepted). Only kc9k itself keeps working.
Everything comes back by itself when the lock ends; programs already
running keep the lost privileges until you sign in again.`, 1)
	if i := strings.Index(strictCmd.Long, "\n\nIf something goes wrong"); i >= 0 {
		strictCmd.Long = strictCmd.Long[:i]
	}
	strictCmd.Long = strings.Replace(strictCmd.Long, "sudo is taken away only while", "administrators are denied only while", 1)
	noEscapeCmd.Long = `With no-escape on, the recovery environment is off (Reset this PC, Startup
Repair and its command prompt), automatic repair doesn't start, and the boot
menu (F8 included) is hidden. Safe Mode stops being a way out: KC9K's
service runs there, and with no-escape freezes and strict mode hold there
too. It can't be turned off during a lock.

Booting a USB stick still works unless the firmware is locked with a password.
Test it in a virtual machine first.`

	rootCmd.AddCommand(serviceCmd, agentCmd, installCmd, uninstallCmd, finishUninstallCmd, watchdogCmd)
}

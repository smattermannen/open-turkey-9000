package winapi

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const testPipeSDDL = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;OW)(A;;GA;;;WD)"

func testPipeName(t *testing.T) string {
	return fmt.Sprintf(`\\.\pipe\kc9k-test-%d-%s`, os.Getpid(), t.Name())
}

// acceptOne accepts one client on l and dials it.
func acceptOne(t *testing.T, l *Listener, name string) (server, client *PipeConn) {
	t.Helper()
	type res struct {
		c   *PipeConn
		err error
	}
	got := make(chan res, 1)
	go func() { c, err := l.Accept(); got <- res{c, err} }()
	var err error
	for i := 0; i < 100; i++ {
		if client, err = DialPipe(name, time.Second); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	r := <-got
	if r.err != nil {
		t.Fatalf("accept: %v", r.err)
	}
	return r.c, client
}

// W57: the service's FlushFileBuffers had no limit, so a client that
// never read held a pipe slot for ever.
func TestWinPipeFlushWithinAClientThatNeverReads(t *testing.T) {
	name := testPipeName(t)
	l, err := Listen(name, testPipeSDDL)
	if err != nil {
		t.Fatal(err)
	}
	server, client := acceptOne(t, l, name)
	defer client.Close()
	if _, err := server.Write([]byte("the last frame")); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	if err := server.FlushWithin(200 * time.Millisecond); !errors.Is(err, ErrFlushTimeout) {
		t.Fatalf("flush with a client that never reads: %v, want ErrFlushTimeout", err)
	}
	if d := time.Since(began); d > 3*time.Second {
		t.Fatalf("flush waited %v", d)
	}
	server.Close()

	// A client that reads: the flush ends with its read.
	server, client2 := acceptOne(t, l, name)
	defer client2.Close()
	defer server.Close()
	if _, err := server.Write([]byte("read me")); err != nil {
		t.Fatal(err)
	}
	go func() {
		b := make([]byte, 16)
		_, _ = client2.Read(b)
	}()
	if err := server.FlushWithin(5 * time.Second); err != nil {
		t.Fatalf("flush with a client that reads: %v", err)
	}
}

// W57: after its instances were all closed (a failed Connect), Accept
// made the next one without FILE_FLAG_FIRST_PIPE_INSTANCE and so joined
// a pipe someone else made under the name meanwhile.
func TestWinPipeAcceptWithNoneOpenIsTheFirstInstance(t *testing.T) {
	name := testPipeName(t)
	l, err := Listen(name, testPipeSDDL)
	if err != nil {
		t.Fatal(err)
	}
	server, client := acceptOne(t, l, name)
	client.Close()
	server.Close()

	n, _ := windows.UTF16PtrFromString(name)
	squat, err := windows.CreateNamedPipe(n, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_TYPE_BYTE|windows.PIPE_WAIT, windows.PIPE_UNLIMITED_INSTANCES, 4096, 4096, 0, nil)
	if err != nil {
		t.Fatalf("another program's pipe: %v", err)
	}

	got := make(chan error, 1)
	go func() {
		c, err := l.Accept()
		if c != nil {
			c.Close()
		}
		got <- err
	}()
	select {
	case err := <-got:
		if err != windows.ERROR_ACCESS_DENIED {
			t.Fatalf("Accept with the name taken: %v, want ERROR_ACCESS_DENIED", err)
		}
	case <-time.After(3 * time.Second):
		if c, err := DialPipe(name, time.Second); err == nil {
			c.Close()
		}
		<-got
		windows.CloseHandle(squat)
		t.Fatal("Accept joined the other program's pipe")
	}

	// While one of ours is open, more instances join it.
	windows.CloseHandle(squat)
	server, client = acceptOne(t, l, name)
	defer server.Close()
	defer client.Close()
	server2, client2 := acceptOne(t, l, name)
	server2.Close()
	client2.Close()
}

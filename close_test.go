package claude

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

type failingCloser struct{ err error }

func (f failingCloser) Close() error                { return f.err }
func (f failingCloser) Write(p []byte) (int, error) { return len(p), nil }

var _ io.WriteCloser = failingCloser{}

func TestCloseReportsAFailedClose(t *testing.T) {
	broken := errors.New("disk on fire")
	client := &Client{sessions: map[string]*Session{
		"a": {ID: "a", cancel: func() {}, stdin: failingCloser{broken}},
	}}
	if err := client.Close(); !errors.Is(err, broken) {
		t.Fatalf("Close() = %v, want the session's error", err)
	}
	if len(client.sessions) != 0 {
		t.Fatal("a session whose close failed is still listed")
	}
}

func TestCloseAcceptsAnInputThatIsClosedAlready(t *testing.T) {
	s := &Session{ID: "a", cancel: func() {}, stdin: failingCloser{os.ErrClosed}}
	if err := s.Close(); err != nil {
		t.Fatalf("Close() = %v, want nil", err)
	}
}

func TestStopProcessAcceptsOneThatEndedByItself(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs true(1)")
	}
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if err := stopProcess(cmd); err != nil {
		t.Fatalf("stopProcess() = %v, want nil", err)
	}
	if err := stopProcess(nil); err != nil {
		t.Fatalf("stopProcess(nil) = %v, want nil", err)
	}
}

func TestWithCleanupKeepsTheErrorItself(t *testing.T) {
	cause, cleanup := errors.New("cause"), errors.New("cleanup")
	if got := withCleanup(cause, nil); got != cause {
		t.Fatalf("got %v, want the same error value", got)
	}
	got := withCleanup(cause, cleanup)
	if !errors.Is(got, cause) || !errors.Is(got, cleanup) {
		t.Fatalf("got %v, want both errors", got)
	}
}

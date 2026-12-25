//go:build unix

package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasnstest"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "indicadores-sns")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build cmd/indicadores-sns test binary: %v\n%s", err, out)
	}
	return bin
}

func TestMainBlankBaseURLFailsClosed(t *testing.T) {
	bin := buildTestBinary(t)

	var proxyHits atomic.Int32
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxySrv.Close()

	for _, envVal := range []string{"", "   \t  "} {
		t.Run(fmt.Sprintf("%q", envVal), func(t *testing.T) {
			proxyHits.Store(0)
			cmd := exec.Command(bin, "waiting-lists")
			cmd.Env = append(os.Environ(),
				"INDICADORES_SNS_BASE_URL="+envVal,
				"HTTP_PROXY="+proxySrv.URL,
				"HTTPS_PROXY="+proxySrv.URL,
				"NO_PROXY=",
			)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("expected exit error, got err=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			if exitErr.ExitCode() != 2 {
				t.Fatalf("exit code = %d, want 2 (stderr=%q)", exitErr.ExitCode(), stderr.String())
			}
			if proxyHits.Load() != 0 {
				t.Fatalf("unexpected proxy hits: %d", proxyHits.Load())
			}
			if !strings.Contains(stderr.String(), "INDICADORES_SNS_BASE_URL") {
				t.Fatalf("stderr missing INDICADORES_SNS_BASE_URL diagnostic: %q", stderr.String())
			}
		})
	}
}

func TestMainBrokenStdoutPipeExits1InsteadOfSIGPIPE(t *testing.T) {
	bin := buildTestBinary(t)
	tests := []struct {
		name  string
		args  []string
		stdin string
	}{
		{"version json", []string{"version"}, ""},
		{"version human", []string{"version", "--human"}, ""},
		{"help general", []string{"help"}, ""},
		{"help ranking", []string{"help", "ranking"}, ""},
		{"mcp ping", []string{"mcp"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe: %v", err)
			}
			_ = r.Close()
			defer w.Close()
			cmd := exec.Command(bin, tt.args...)
			if tt.stdin != "" {
				cmd.Stdin = strings.NewReader(tt.stdin)
			}
			cmd.Stdout = w
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err = cmd.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("expected exit error on broken stdout pipe, got %v (stderr=%q)", err, stderr.String())
			}
			if exitErr.ExitCode() != 1 {
				t.Fatalf("exit code = %d, want 1 (stderr=%q)", exitErr.ExitCode(), stderr.String())
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatal("expected diagnostics on stderr for broken stdout pipe")
			}
		})
	}
}

func TestMainSIGTERMTerminatesStuckStdoutPipe(t *testing.T) {
	bin := buildTestBinary(t)
	fake := inclasnstest.New(t)
	fake.SetText("indicator.definition.8200", strings.Repeat("A", 1<<20))
	var answered atomic.Int32
	served := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fake.Config.Handler.ServeHTTP(w, r)
		if answered.Add(1) == 2 {
			close(served)
		}
	}))
	defer srv.Close()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()
	cmd := exec.Command(bin, "sheet", "160")
	cmd.Env = append(os.Environ(), "INDICADORES_SNS_BASE_URL="+srv.URL)
	cmd.Stdout = w
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("cmd.Start: %v", err)
	}
	_ = w.Close()
	select {
	case <-served:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("timed out waiting for HTTP response")
	}
	time.Sleep(150 * time.Millisecond)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("Signal(SIGTERM): %v", err)
	}
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	select {
	case err := <-waitDone:
		if err == nil {
			t.Fatal("expected non-zero exit after SIGTERM on stuck stdout pipe")
		}
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("process survived SIGTERM while blocked on undrained stdout pipe")
	}
}

func TestMainSIGTERMTerminatesPrefilledStdoutPipe(t *testing.T) {
	bin := buildTestBinary(t)
	for _, args := range [][]string{{"version"}, {"help"}, {"help", "ranking"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe: %v", err)
			}
			defer r.Close()
			fillPipePortably(t, w)
			cmd := exec.Command(bin, args...)
			cmd.Stdout = w
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Start(); err != nil {
				_ = w.Close()
				t.Fatalf("cmd.Start: %v", err)
			}
			_ = w.Close()
			time.Sleep(40 * time.Millisecond)
			_ = cmd.Process.Signal(syscall.SIGTERM)
			waitDone := make(chan error, 1)
			go func() { waitDone <- cmd.Wait() }()
			select {
			case err := <-waitDone:
				if err == nil {
					t.Fatal("expected non-zero exit after SIGTERM on prefilled stdout pipe")
				}
			case <-time.After(1500 * time.Millisecond):
				_ = cmd.Process.Kill()
				t.Fatal("process hung on prefilled stdout pipe after SIGTERM")
			}
		})
	}
}

func TestMainRunsAgainstALoopbackServer(t *testing.T) {
	bin := buildTestBinary(t)
	srv := inclasnstest.New(t)
	for args, want := range map[string]int{"waiting-lists --ccaa MD": 0, "sheet 9999": 3, "ranking 160 --year 1989": 2} {
		cmd := exec.Command(bin, strings.Fields(args)...)
		cmd.Env = append(os.Environ(), "INDICADORES_SNS_BASE_URL="+srv.URL, "HTTP_PROXY=http://127.0.0.1:1")
		out, _ := cmd.CombinedOutput()
		if got := cmd.ProcessState.ExitCode(); got != want {
			t.Errorf("%s: exit = %d, want %d\n%s", args, got, want, out)
		}
	}
}

func fillPipePortably(t *testing.T, w *os.File) {
	t.Helper()
	chunk := bytes.Repeat([]byte("X"), 4096)
	for {
		done := make(chan error, 1)
		go func() { _, err := w.Write(chunk); done <- err }()
		select {
		case err := <-done:
			if err != nil {
				return
			}
		case <-time.After(30 * time.Millisecond):
			return
		}
	}
}

func TestMainInvalidBaseURLOnFullStderrPipeExitsBoundedAndHandlesSIGTERM(t *testing.T) {
	bin := buildTestBinary(t)
	for _, args := range [][]string{{"waiting-lists"}, {"waiting-lists", "--human"}, {"mcp"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe: %v", err)
			}
			defer r.Close()
			fillPipePortably(t, w)
			cmd := exec.Command(bin, args...)
			cmd.Env = append(os.Environ(), "INDICADORES_SNS_BASE_URL=")
			cmd.Stderr = w
			if err := cmd.Start(); err != nil {
				_ = w.Close()
				t.Fatalf("cmd.Start: %v", err)
			}
			_ = w.Close()
			time.Sleep(40 * time.Millisecond)
			_ = cmd.Process.Signal(syscall.SIGTERM)
			waitDone := make(chan error, 1)
			go func() { waitDone <- cmd.Wait() }()
			select {
			case err := <-waitDone:
				if err == nil {
					t.Fatal("expected non-zero exit for blank INDICADORES_SNS_BASE_URL")
				}
			case <-time.After(1500 * time.Millisecond):
				_ = cmd.Process.Kill()
				t.Fatal("process hung on full stderr pipe after SIGTERM")
			}
		})
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/thoriqakbar0/garden/internal/contracttest"
)

func TestGardenBinaryHostsOfficialEveEndToEnd(t *testing.T) {
	root := os.Getenv("GARDEN_EVE_PARITY_FIXTURE_ROOT")
	if root == "" {
		t.Skip("set GARDEN_EVE_PARITY_FIXTURE_ROOT or run make test-official")
	}
	binary := filepath.Join(t.TempDir(), "garden")
	build := exec.Command("go", "build", "-trimpath", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Garden: %v\n%s", err, output)
	}

	address := availableCLIAddress(t)
	command := exec.Command(binary, "serve", "--runtime", "eve", "--root", root, "--addr", address)
	var output lockedBuffer
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	t.Cleanup(func() {
		if command.ProcessState == nil || !command.ProcessState.Exited() {
			_ = command.Process.Signal(os.Interrupt)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("stop Garden official host: %v\n%s", err, output.String())
			}
		case <-time.After(15 * time.Second):
			_ = command.Process.Kill()
			t.Errorf("Garden official host did not stop\n%s", output.String())
		}
	})

	baseURL := "http://" + address
	waitForGardenOfficialCLI(t, baseURL, done, &output)
	response, err := (&http.Client{Timeout: 5 * time.Second}).Post(
		baseURL+"/eve/v1/session",
		"application/json",
		bytes.NewBufferString(`{"message":"prove TypeScript plus terminal parity"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("create session status = %d", response.StatusCode)
	}
	var created struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	contracttest.AssertOfficialParityStream(t, baseURL, created.SessionID)
}

func availableCLIAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

func waitForGardenOfficialCLI(t *testing.T, baseURL string, done chan error, output *lockedBuffer) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			done <- err
			t.Fatalf("Garden official host exited during startup: %v\n%s", err, output.String())
		default:
		}
		response, err := (&http.Client{Timeout: 500 * time.Millisecond}).Get(baseURL + "/eve/v1/health")
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("Garden official host did not become ready\n%s", output.String())
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

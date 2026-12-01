package evehost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/thoriqakbar0/garden/internal/contracttest"
)

func TestOfficialEveAuthoredTypeScriptAndSandboxTerminal(t *testing.T) {
	root := os.Getenv("GARDEN_EVE_PARITY_FIXTURE_ROOT")
	if root == "" {
		t.Skip("set GARDEN_EVE_PARITY_FIXTURE_ROOT to the deterministic official Eve parity fixture")
	}
	address := availableLoopbackAddress(t)
	host, err := Open(root, address)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var output safeBuffer
	done := make(chan error, 1)
	go func() { done <- host.Run(ctx, &output, &output) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("stop official Eve: %v\n%s", err, output.String())
			}
		case <-time.After(10 * time.Second):
			t.Error("official Eve did not stop")
		}
	})

	baseURL := "http://" + address
	waitForOfficialEve(t, baseURL, done, &output)
	assertOfficialToolDiscovered(t, baseURL)
	sessionID := createOfficialSession(t, baseURL)
	contracttest.AssertOfficialParityStream(t, baseURL, sessionID)
}

func availableLoopbackAddress(t *testing.T) string {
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

func waitForOfficialEve(t *testing.T, baseURL string, done chan error, output *safeBuffer) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			done <- err
			t.Fatalf("official Eve exited during startup: %v\n%s", err, output.String())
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
	t.Fatalf("official Eve did not become ready\n%s", output.String())
}

func assertOfficialToolDiscovered(t *testing.T, baseURL string) {
	t.Helper()
	response, err := (&http.Client{Timeout: 5 * time.Second}).Get(baseURL + "/eve/v1/info")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("official Eve info status = %d", response.StatusCode)
	}
	var payload struct {
		Diagnostics struct {
			DiscoveryErrors int `json:"discoveryErrors"`
		} `json:"diagnostics"`
		Tools struct {
			Static []struct {
				LogicalPath string `json:"logicalPath"`
				Name        string `json:"name"`
			} `json:"static"`
		} `json:"tools"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Diagnostics.DiscoveryErrors != 0 {
		t.Fatalf("official Eve discovery errors = %d", payload.Diagnostics.DiscoveryErrors)
	}
	for _, tool := range payload.Tools.Static {
		if tool.Name == "typescript_echo" && tool.LogicalPath == "tools/typescript_echo.ts" {
			return
		}
	}
	t.Fatalf("official Eve authored tools = %+v", payload.Tools.Static)
}

func createOfficialSession(t *testing.T, baseURL string) string {
	t.Helper()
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
	var payload struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.SessionID == "" {
		t.Fatal("official Eve returned an empty session id")
	}
	return payload.SessionID
}

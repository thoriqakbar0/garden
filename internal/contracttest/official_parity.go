package contracttest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"
)

// AssertOfficialParityStream verifies the Eve v27 wire format and the fixture's
// sandboxed Bash call, authored TypeScript call, and completed reply.
func AssertOfficialParityStream(t *testing.T, baseURL, sessionID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	streamURL := baseURL + "/eve/v1/session/" + url.PathEscape(sessionID) + "/stream?startIndex=0"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	assertStatusAndContentType(t, response, http.StatusOK, "application/x-ndjson; charset=utf-8")
	assertHeader(t, response, "x-eve-stream-version", "27")

	const expectedReply = "bash=sandbox-terminal-1to1; authored=authored-typescript; " +
		"value=GARDEN-1TO1:sandbox-terminal-1to1"
	var replyPartID string
	var foundBash, foundTypeScript bool
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var record struct {
			Facts []officialParityFact `json:"facts"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("decode official Eve stream event: %v", err)
		}
		for _, event := range record.Facts {
			data := event.Data
			switch event.Type {
			case "call.settled":
				if data.Outcome != "completed" {
					t.Fatalf("official Eve call failed: %s", line)
				}
				switch data.CallID {
				case "garden-bash":
					foundBash = data.Output.ExitCode != nil && *data.Output.ExitCode == 0 &&
						data.Output.Stdout == "sandbox-terminal-1to1"
				case "garden-typescript":
					foundTypeScript = data.Output.Marker == "authored-typescript" &&
						data.Output.Value == "GARDEN-1TO1:sandbox-terminal-1to1"
				}
			case "content.completed":
				if data.Value == expectedReply {
					replyPartID = data.PartID
				}
			case "turn.settled":
				if data.Outcome != "completed" {
					t.Fatalf("official Eve turn failed: %s", line)
				}
				foundReply := replyPartID != "" && slices.Contains(data.Reply, replyPartID)
				if !foundBash || !foundTypeScript || !foundReply {
					t.Fatalf("official Eve evidence: bash=%t TypeScript=%t reply=%t",
						foundBash, foundTypeScript, foundReply)
				}
				return
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatal("official Eve stream ended before turn.settled")
}

type officialParityFact struct {
	Type string `json:"type"`
	Data struct {
		CallID  string   `json:"callId"`
		Outcome string   `json:"outcome"`
		PartID  string   `json:"partId"`
		Reply   []string `json:"reply"`
		Value   string   `json:"value"`
		Output  struct {
			ExitCode *int   `json:"exitCode"`
			Marker   string `json:"marker"`
			Stdout   string `json:"stdout"`
			Value    string `json:"value"`
		} `json:"output"`
	} `json:"data"`
}

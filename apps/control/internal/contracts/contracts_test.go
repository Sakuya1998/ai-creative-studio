package contracts

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok { t.Fatal("runtime.Caller failed") }
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../../../"))
	return root
}

func fixtureFiles(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil { t.Fatal(err) }
	if len(files) == 0 { t.Fatalf("no fixtures matched %s", pattern) }
	return files
}

func TestCommandFixturesAgainstCanonicalSchema(t *testing.T) {
	root := repoRoot(t)
	schemaRoot := filepath.Join(root, "packages/contracts/jsonschema")
	dir := filepath.Join(root, "packages/contracts/fixtures/agent.execution.requested.v1")
	for _, path := range fixtureFiles(t, filepath.Join(dir, "valid-*.json")) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path); if err != nil { t.Fatal(err) }
			if err := ValidateSchema(schemaRoot, "agent.execution.requested.v1.schema.json", raw); err != nil { t.Fatal(err) }
			envelope, payload, err := DecodeExecutionRequest(raw); if err != nil { t.Fatal(err) }
			if envelope.MessageType != "agent.execution.requested.v1" || payload.ExecutionID == "" { t.Fatal("typed decode lost required identity") }
		})
	}
	for _, path := range fixtureFiles(t, filepath.Join(dir, "invalid-*.json")) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path); if err != nil { t.Fatal(err) }
			if err := ValidateSchema(schemaRoot, "agent.execution.requested.v1.schema.json", raw); err == nil { t.Fatal("invalid fixture unexpectedly accepted") }
		})
	}
}

func TestEventFixturesAgainstCanonicalSchema(t *testing.T) {
	root := repoRoot(t)
	schemaRoot := filepath.Join(root, "packages/contracts/jsonschema")
	dir := filepath.Join(root, "packages/contracts/fixtures/agent.execution.event.v1")
	for _, path := range fixtureFiles(t, filepath.Join(dir, "valid-*.json")) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path); if err != nil { t.Fatal(err) }
			if err := ValidateSchema(schemaRoot, "agent.execution.event.v1.schema.json", raw); err != nil { t.Fatal(err) }
			var envelope Envelope
			if err := jsonUnmarshalEnvelope(raw, &envelope); err != nil { t.Fatal(err) }
			if !strings.HasPrefix(envelope.MessageType, "agent.execution.") { t.Fatalf("unexpected event type %q", envelope.MessageType) }
		})
	}
}

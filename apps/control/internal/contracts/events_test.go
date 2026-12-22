package contracts

import (
    "os"
    "path/filepath"
    "testing"
)

func TestEventFixturesDecodeIntoTypedPayloads(t *testing.T) {
    root := repoRoot(t)
    schemaRoot := filepath.Join(root, "packages/contracts/jsonschema")
    dir := filepath.Join(root, "packages/contracts/fixtures/agent.execution.event.v1")
    for _, path := range fixtureFiles(t, filepath.Join(dir, "valid-*.json")) {
        t.Run(filepath.Base(path), func(t *testing.T) {
            raw, err := os.ReadFile(path)
            if err != nil { t.Fatal(err) }
            if err := ValidateSchema(schemaRoot, "agent.execution.event.v1.schema.json", raw); err != nil { t.Fatal(err) }
            event, err := DecodeExecutionEvent(raw)
            if err != nil { t.Fatal(err) }
            if event.Envelope.MessageType == "" || eventBase(event.Payload).EventSequence < 1 {
                t.Fatal("typed event lost message or sequence identity")
            }
        })
    }
}

func TestDecodeExecutionEventRejectsUnknownType(t *testing.T) {
    raw := []byte(`{"message_type":"agent.execution.unknown.v1","payload":{}}`)
    if _, err := DecodeExecutionEvent(raw); err == nil {
        t.Fatal("unknown event type unexpectedly accepted")
    }
}

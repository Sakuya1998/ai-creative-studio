package contracts

import (
    "encoding/json"
    "os"
    "path/filepath"
    "testing"
)

func TestCheckpointFixturesAgainstCanonicalSchemaAndTypedModel(t *testing.T) {
    root := repoRoot(t)
    schemaRoot := filepath.Join(root, "packages/contracts/jsonschema")
    dir := filepath.Join(root, "packages/contracts/fixtures/agent.session.checkpoint.v1")

    for _, path := range fixtureFiles(t, filepath.Join(dir, "valid-*.json")) {
        t.Run(filepath.Base(path), func(t *testing.T) {
            raw, err := os.ReadFile(path)
            if err != nil { t.Fatal(err) }
            if err := ValidateSchema(schemaRoot, "agent.session.checkpoint.v1.schema.json", raw); err != nil { t.Fatal(err) }
            var metadata SessionCheckpointMetadata
            if err := json.Unmarshal(raw, &metadata); err != nil { t.Fatal(err) }
            if err := metadata.ValidateIdentity(); err != nil { t.Fatal(err) }
        })
    }

    for _, path := range fixtureFiles(t, filepath.Join(dir, "invalid-*.json")) {
        t.Run(filepath.Base(path), func(t *testing.T) {
            raw, err := os.ReadFile(path)
            if err != nil { t.Fatal(err) }
            var metadata SessionCheckpointMetadata
            if err := json.Unmarshal(raw, &metadata); err != nil { t.Fatal(err) }
            if filepath.Base(path) == "invalid-thread-mismatch.json" {
                if err := ValidateSchema(schemaRoot, "agent.session.checkpoint.v1.schema.json", raw); err != nil { t.Fatalf("schema should allow cross-field invariant: %v", err) }
                if err := metadata.ValidateIdentity(); err == nil { t.Fatal("thread/session mismatch unexpectedly accepted") }
            } else if err := ValidateSchema(schemaRoot, "agent.session.checkpoint.v1.schema.json", raw); err == nil {
                t.Fatal("invalid checkpoint fixture unexpectedly accepted")
            }
        })
    }
}

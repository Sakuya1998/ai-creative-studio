package config

import (
	"strings"
	"testing"
)

func TestLoadHTTPAddress(t *testing.T) {
	for _, tc := range []struct {
		name, raw, want string
	}{
		{name: "missing"},
		{name: "blank", raw: "  "},
		{name: "missing port", raw: "localhost"},
		{name: "non-numeric port", raw: "localhost:http"},
		{name: "out of range", raw: "localhost:65536"},
		{name: "invalid host", raw: "invalid host:8080"},
		{name: "loopback", raw: " 127.0.0.1:8080 ", want: "127.0.0.1:8080"},
		{name: "wildcard", raw: ":8080", want: ":8080"},
		{name: "IPv6", raw: "[::1]:8080", want: "[::1]:8080"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(func(key string) string {
				if key != "CONTROL_HTTP_ADDR" {
					t.Fatalf("unexpected setting %q", key)
				}
				return tc.raw
			})
			if tc.want == "" {
				if err == nil || !strings.Contains(err.Error(), "CONTROL_HTTP_ADDR") {
					t.Fatalf("expected an address configuration error, got %v", err)
				}
				return
			}
			if err != nil || got.HTTPAddr != tc.want {
				t.Fatalf("Load() = %+v, %v; want address %q", got, err, tc.want)
			}
		})
	}
}

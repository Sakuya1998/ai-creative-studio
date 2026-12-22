package config

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"unicode"
)

const httpAddrEnv = "CONTROL_HTTP_ADDR"

type Config struct {
	HTTPAddr string
}

func Load(getenv func(string) string) (Config, error) {
	addr := strings.TrimSpace(getenv(httpAddrEnv))
	if addr == "" {
		return Config{}, errors.New(httpAddrEnv + " is required")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || strings.ContainsFunc(host, unicode.IsSpace) {
		return Config{}, errors.New(httpAddrEnv + " must be a host:port address")
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return Config{}, errors.New(httpAddrEnv + " must specify a numeric port between 0 and 65535")
	}
	return Config{HTTPAddr: addr}, nil
}

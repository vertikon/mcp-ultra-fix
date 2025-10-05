package telemetry

import "github.com/vertikon/mcp-ultra-fix/pkg/logger"

type Telemetry struct {
	Log logger.Logger
}

func Init() (*Telemetry, error) {
	return &Telemetry{Log: logger.New()}, nil
}

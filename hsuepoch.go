package traefik_hsuepoch

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Config holds configuration for the plugin
type Config struct {
	HeaderName string `json:"headerName,omitempty"`
	Format     string `json:"format,omitempty"` // "milliseconds" or "formatted"
}

// CreateConfig initializes the default config
func CreateConfig() *Config {
	return &Config{
		HeaderName: "HS-UEpoch",
		Format:     "milliseconds",
	}
}

// HsUEpoch holds the middleware instance
type HsUEpoch struct {
	next       http.Handler
	name       string
	headerName string
	format     string
}

// New builds a new instance of the middleware
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if config.HeaderName == "" {
		config.HeaderName = "HS-UEpoch"
	}
	if config.Format == "" {
		config.Format = "milliseconds"
	}

	return &HsUEpoch{
		next:       next,
		name:       name,
		headerName: config.HeaderName,
		format:     config.Format,
	}, nil
}

func (h *HsUEpoch) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// Get current time in milliseconds
	now := time.Now()
	msec := now.UnixMilli()

	var headerValue string
	if h.format == "formatted" {
		// Format as YYYYMMDDHHMMSS.mmm (similar to nginx $msec)
		headerValue = now.Format("20060102150405.000")
	} else {
		// Default to milliseconds timestamp
		headerValue = fmt.Sprintf("%d", msec)
	}

	// Set response header (similar to nginx behavior)
	rw.Header().Set(h.headerName, headerValue)

	// Also set request header for downstream services if needed
	req.Header.Set(h.headerName, headerValue)

	h.next.ServeHTTP(rw, req)
}

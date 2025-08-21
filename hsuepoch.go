package traefik_hsuepoch

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Config holds no configuration for now
type Config struct{}

// CreateConfig initializes the config
func CreateConfig() *Config {
	return &Config{}
}

type HsUEpoch struct {
	next http.Handler
	name string
}

// New builds a new instance of the middleware
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	return &HsUEpoch{
		next: next,
		name: name,
	}, nil
}

func (h *HsUEpoch) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// compute current time in milliseconds
	msec := time.Now().UnixMilli()
	// add header
	req.Header.Set("HS-UEpoch", time.UnixMilli(msec).Format("20060102150405.000"))
	// OR directly send integer as string
	rw.Header().Set("HS-UEpoch", fmt.Sprintf("%d", msec))

	h.next.ServeHTTP(rw, req)
}

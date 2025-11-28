package proxy

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
)

// RunReadOnlyProxy starts the read-only proxy server.
// It blocks until the server stops or encounters a fatal error.
func RunReadOnlyProxy() error {
	listenSocket := GetEnv("LISTEN_SOCKET", DefaultROListenSocket)
	upstreamSocket := GetEnv("UPSTREAM_SOCKET", DefaultUpstreamSocket)

	if err := EnsureParentDir(listenSocket); err != nil {
		return fmt.Errorf("failed to prepare directory for %s: %w", listenSocket, err)
	}
	RemoveIfExists(listenSocket)

	proxy := NewUnixReverseProxy(upstreamSocket, AllowReadOnly)

	listener, err := net.Listen("unix", listenSocket)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", listenSocket, err)
	}
	EnsureSocketMode(listenSocket, ROSocketPermissions)

	server := &http.Server{Handler: LogRequests(proxy)}

	log.Printf("Read-only proxy listening on %s -> %s", listenSocket, upstreamSocket)
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("proxy server error: %w", err)
	}
	return nil
}

// AllowReadOnly is an AllowFunc that permits only read operations.
// It allows GET, HEAD, OPTIONS unconditionally, and POST requests to
// the cursor API only if they don't contain write-operation keywords.
func AllowReadOnly(r *http.Request, peek BodyPeeker) error {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return nil
	case http.MethodPost:
		if IsCursorPath(r.URL.Path) {
			body, err := peek(128 * 1024)
			if err != nil {
				return err
			}
			var payload struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal(body, &payload); err == nil && payload.Query != "" {
				upper := strings.ToUpper(payload.Query)
				tokens := strings.FieldsFunc(upper, func(r rune) bool {
					return r < 'A' || r > 'Z'
				})
				forbiddenKeywords := map[string]struct{}{
					"INSERT":   {},
					"UPDATE":   {},
					"UPSERT":   {},
					"REMOVE":   {},
					"REPLACE":  {},
					"TRUNCATE": {},
					"DROP":     {},
				}
				for _, token := range tokens {
					if _, forbidden := forbiddenKeywords[token]; forbidden {
						return fmt.Errorf("forbidden keyword %q detected in AQL", token)
					}
				}
				return nil
			}
			// Fallback: conservative scan of raw body
			upper := strings.ToUpper(string(body))
			for _, keyword := range []string{"INSERT", "UPDATE", "UPSERT", "REMOVE", "REPLACE", "TRUNCATE", "DROP"} {
				if strings.Contains(upper, keyword) {
					return fmt.Errorf("forbidden keyword %q detected in request body", keyword)
				}
			}
			return nil
		}
	case http.MethodPut, http.MethodDelete:
		if IsCursorPath(r.URL.Path) {
			return nil
		}
	}
	return fmt.Errorf("method %s not permitted on %s", r.Method, r.URL.Path)
}

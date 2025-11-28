package proxy

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
)

// RunReadWriteProxy starts the read-write proxy server.
// It blocks until the server stops or encounters a fatal error.
func RunReadWriteProxy() error {
	listenSocket := GetEnv("LISTEN_SOCKET", DefaultRWListenSocket)
	upstreamSocket := GetEnv("UPSTREAM_SOCKET", DefaultUpstreamSocket)

	if err := EnsureParentDir(listenSocket); err != nil {
		return fmt.Errorf("failed to prepare directory for %s: %w", listenSocket, err)
	}
	RemoveIfExists(listenSocket)

	proxy := NewUnixReverseProxy(upstreamSocket, AllowReadWrite)

	listener, err := net.Listen("unix", listenSocket)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", listenSocket, err)
	}
	EnsureSocketMode(listenSocket, RWSocketPermissions)

	server := &http.Server{Handler: LogRequests(proxy)}

	log.Printf("Read-write proxy listening on %s -> %s", listenSocket, upstreamSocket)
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("proxy server error: %w", err)
	}
	return nil
}

// AllowReadWrite is an AllowFunc that permits read and write operations.
// It allows all read-only operations plus document CRUD, import, collection,
// and index management operations.
func AllowReadWrite(r *http.Request, peek BodyPeeker) error {
	if err := AllowReadOnly(r, peek); err == nil {
		return nil
	}

	path := r.URL.Path
	switch r.Method {
	case http.MethodPost:
		if IsCursorPath(path) || strings.Contains(path, "/_api/import") || strings.Contains(path, "/_api/document") || strings.Contains(path, "/_api/collection") || strings.Contains(path, "/_api/index") {
			return nil
		}
	case http.MethodPut, http.MethodPatch, http.MethodDelete:
		if strings.Contains(path, "/_api/document") || strings.Contains(path, "/_api/collection") || strings.Contains(path, "/_api/index") {
			return nil
		}
	}

	return fmt.Errorf("method %s not permitted on %s", r.Method, path)
}

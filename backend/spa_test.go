package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// A path that climbs out of the static dir must answer the same whether or not
// the file it points at exists, or the status tells a caller which server paths
// exist (CodeQL #26).
func TestSpaHandlerTraversalDoesNotRevealOutsideFiles(t *testing.T) {
	root := t.TempDir()
	static := filepath.Join(root, "static")
	require.NoError(t, os.MkdirAll(static, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(static, "index.html"), []byte("index"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "secret.txt"), []byte("top secret"), 0o600))
	h := SpaHandler{staticPath: static, indexPath: "index.html"}

	serve := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	existing, missing := serve("/../secret.txt"), serve("/../missing.txt")
	require.NotContains(t, existing.Body.String(), "top secret")
	require.Equal(t, missing.Code, existing.Code, "status for an existing outside file differs from a missing one")
}

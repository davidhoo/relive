package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBuiltAssetNegotiation(t *testing.T) {
	dir := t.TempDir()
	name := "app-Ab12Cd34.js"
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("original"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, name+".gz"), []byte("compressed"), 0600))
	r := gin.New()
	r.Group("", cacheBuiltAssets(dir)).Static("/assets", dir)
	for _, tc := range []struct{ accept, encoding, body string }{
		{"br, gzip", "gzip", "compressed"},
		{"gzip;q=0, *;q=1", "", "original"},
		{"", "", "original"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/assets/"+name, nil)
		req.Header.Set("Accept-Encoding", tc.accept)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, 200, w.Code)
		require.Equal(t, tc.encoding, w.Header().Get("Content-Encoding"))
		require.Equal(t, "Accept-Encoding", w.Header().Get("Vary"))
		require.Contains(t, w.Header().Get("Cache-Control"), "immutable")
		require.Equal(t, tc.body, w.Body.String())
	}
}

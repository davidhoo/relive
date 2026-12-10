package router

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Vite content-hashed assets can be cached across deployments.
var hashedAsset = regexp.MustCompile(`^/([A-Za-z0-9_.-]+-[A-Za-z0-9_-]{8}\.(js|css))$`)

func cacheBuiltAssets(dir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("filepath")
		if !hashedAsset.MatchString(name) {
			return
		}
		path := filepath.Join(dir, name[1:])
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return
		}
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Writer.Header().Add("Vary", "Accept-Encoding")
		if !acceptsGzip(strings.Join(c.Request.Header.Values("Accept-Encoding"), ",")) {
			return
		}
		file, err := os.Open(path + ".gz")
		if err != nil {
			return
		}
		defer file.Close()
		c.Header("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
		c.Header("Content-Encoding", "gzip")
		http.ServeContent(c.Writer, c.Request, name, info.ModTime(), file)
		c.Abort()
	}
}

func acceptsGzip(header string) bool {
	wildcard := false
	for _, entry := range strings.Split(header, ",") {
		encoding, params, _ := strings.Cut(entry, ";")
		var quality float64 = 1
		if params != "" {
			key, value, _ := strings.Cut(strings.TrimSpace(params), "=")
			if !strings.EqualFold(strings.TrimSpace(key), "q") {
				continue
			}
			quality, _ = strconv.ParseFloat(strings.TrimSpace(value), 64)
		}
		switch strings.ToLower(strings.TrimSpace(encoding)) {
		case "gzip":
			return quality > 0 && quality <= 1
		case "*":
			wildcard = quality > 0 && quality <= 1
		}
	}
	return wildcard
}

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

type staticServer struct {
	fsys  fs.FS
	mu    sync.Mutex
	cache map[string]*staticAsset
}

type staticAsset struct {
	data         []byte
	gzip         []byte
	etag         string
	contentType  string
	cacheControl string
}

func newStaticServer(fsys fs.FS) *staticServer {
	return &staticServer{fsys: fsys, cache: make(map[string]*staticAsset)}
}

func (s *staticServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	asset, err := s.asset(name)
	if err != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}

	h := w.Header()
	h.Set("Content-Type", asset.contentType)
	h.Set("ETag", asset.etag)
	h.Set("Cache-Control", asset.cacheControl)
	h.Set("Vary", "Accept-Encoding")
	if etagMatches(r.Header.Get("If-None-Match"), asset.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	body := asset.data
	compressed := asset.gzip != nil && acceptsGzip(r.Header.Get("Accept-Encoding"))
	if compressed {
		h.Set("Content-Encoding", "gzip")
		body = asset.gzip
	} else {
		h.Set("Accept-Ranges", "bytes")
		// Small looping videos rely on byte ranges in mobile browsers. Only
		// uncompressed representations can be ranged safely.
		if r.Header.Get("Range") != "" {
			http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(asset.data))
			return
		}
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (s *staticServer) asset(name string) (*staticAsset, error) {
	s.mu.Lock()
	if asset, ok := s.cache[name]; ok {
		s.mu.Unlock()
		return asset, nil
	}
	s.mu.Unlock()

	data, err := fs.ReadFile(s.fsys, name)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(path.Ext(name))
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		switch ext {
		case ".html":
			contentType = "text/html; charset=utf-8"
		case ".css":
			contentType = "text/css; charset=utf-8"
		case ".js":
			contentType = "text/javascript; charset=utf-8"
		case ".json":
			contentType = "application/json; charset=utf-8"
		case ".svg":
			contentType = "image/svg+xml"
		default:
			contentType = "application/octet-stream"
		}
	}

	sum := sha256.Sum256(data)
	asset := &staticAsset{
		data:         data,
		etag:         `"` + hex.EncodeToString(sum[:12]) + `"`,
		contentType:  contentType,
		cacheControl: "no-cache",
	}
	if strings.HasPrefix(contentType, "image/") {
		asset.cacheControl = "public, max-age=3600"
	}
	if len(data) >= 512 && compressibleType(contentType) {
		var buf bytes.Buffer
		zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		if err == nil {
			_, _ = zw.Write(data)
			_ = zw.Close()
			asset.gzip = buf.Bytes()
		}
	}

	s.mu.Lock()
	if cached, ok := s.cache[name]; ok {
		s.mu.Unlock()
		return cached, nil
	}
	s.cache[name] = asset
	s.mu.Unlock()
	return asset, nil
}

func compressibleType(contentType string) bool {
	contentType = strings.ToLower(contentType)
	return strings.HasPrefix(contentType, "text/") ||
		strings.HasPrefix(contentType, "application/javascript") ||
		strings.HasPrefix(contentType, "application/json") ||
		strings.HasPrefix(contentType, "image/svg+xml")
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(fields[0]), "gzip") {
			continue
		}
		q := 1.0
		for _, param := range fields[1:] {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(param, "q=") {
				if value, err := strconv.ParseFloat(strings.TrimPrefix(param, "q="), 64); err == nil {
					q = value
				}
			}
		}
		return q > 0
	}
	return false
}

func etagMatches(header, etag string) bool {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "*" || part == etag || strings.TrimPrefix(part, "W/") == etag {
			return true
		}
	}
	return false
}

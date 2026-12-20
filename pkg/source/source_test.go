package source

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalSourceAndTraversal(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello world"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "sub")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("bbb"), 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := New(Config{Kind: "local", Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if err := src.Test(context.Background()); err != nil {
		t.Fatal(err)
	}
	entries, err := src.ReadDir(context.Background(), "/")
	if err != nil || len(entries) != 2 {
		t.Fatalf("entries = %+v err=%v", entries, err)
	}
	rc, size, err := src.OpenRange(context.Background(), "/a.txt", 6, 5)
	if err != nil || size != 5 {
		t.Fatalf("range size=%d err=%v", size, err)
	}
	data, _ := io.ReadAll(rc)
	rc.Close()
	if string(data) != "world" {
		t.Fatalf("range data = %q", data)
	}
	if _, _, err := src.OpenRange(context.Background(), "/../a.txt", 0, 1); err == nil {
		t.Fatal("traversal accepted")
	}
	if _, err := CleanPath("/../x"); err == nil {
		t.Fatal("CleanPath accepted traversal")
	}
}

func TestWebDAVAndOpenListAndBridge(t *testing.T) {
	// WebDAV mock.
	dav := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PROPFIND":
			u, _ := r.URL, r.URL
			_ = u
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(207)
			fmt.Fprintf(w, `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:"><d:response><d:href>/dav</d:href><d:propstat><d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop></d:propstat></d:response><d:response><d:href>/dav/movie.mkv</d:href><d:propstat><d:prop><d:getcontentlength>10</d:getcontentlength><d:resourcetype/></d:prop></d:propstat></d:response></d:multistatus>`)
		case "GET":
			http.ServeContent(w, r, "movie.mkv", time.Now(), strings.NewReader("0123456789"))
		}
	}))
	defer dav.Close()
	wd := NewWebDAV(Config{URL: dav.URL + "/dav"})
	entries, err := wd.ReadDir(context.Background(), "/")
	if err != nil || len(entries) != 1 || entries[0].Name != "movie.mkv" || entries[0].Size != 10 {
		t.Fatalf("dav entries = %+v err=%v", entries, err)
	}
	rc, _, err := wd.OpenRange(context.Background(), "/movie.mkv", 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	rc.Close()
	if string(got) != "2345" {
		t.Fatalf("dav range = %q", got)
	}

	// OpenList mock.
	var olBase string
	ol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/me":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": map[string]any{"username": "admin"}})
		case "/api/fs/list":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": map[string]any{"content": []map[string]any{{"name": "movie.mkv", "size": 10, "is_dir": false}}}})
		case "/api/fs/get":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": map[string]any{"name": "movie.mkv", "size": 10, "is_dir": false, "raw_url": olBase + "/raw/movie.mkv"}})
		case "/raw/movie.mkv":
			http.ServeContent(w, r, "movie.mkv", time.Now(), strings.NewReader("abcdefghij"))
		default:
			http.NotFound(w, r)
		}
	}))
	olBase = ol.URL
	defer ol.Close()
	osrc := NewOpenList(Config{URL: ol.URL, Token: "t"})
	if err := osrc.Test(context.Background()); err != nil {
		t.Fatalf("openlist test: %v", err)
	}
	list, err := osrc.ReadDir(context.Background(), "/")
	if err != nil || len(list) != 1 || list[0].Path != "/movie.mkv" {
		t.Fatalf("openlist entries = %+v err=%v", list, err)
	}
	rc, _, err = osrc.OpenRange(context.Background(), "/movie.mkv", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, _ = io.ReadAll(rc)
	rc.Close()
	if string(got) != "def" {
		t.Fatalf("openlist range = %q", got)
	}

	// Bridge over local source with signed token + Range.
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "movie.mkv"), []byte("0123456789"), 0o600)
	src, _ := New(Config{Kind: "local", Root: root})
	bridge := NewBridge([]byte("secret"))
	token, err := bridge.Sign(7, "/movie.mkv", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/api/stream/"+token, nil)
	req.Header.Set("Range", "bytes=4-7")
	rec := httptest.NewRecorder()
	bridge.Serve(rec, req, token, func(id int64) (Source, error) {
		if id != 7 {
			return nil, fmt.Errorf("bad id")
		}
		return src, nil
	})
	if rec.Code != 206 || rec.Body.String() != "4567" || !strings.Contains(rec.Header().Get("Content-Range"), "bytes 4-7/10") {
		t.Fatalf("bridge = %d body=%q headers=%v", rec.Code, rec.Body.String(), rec.Header())
	}
	if _, _, _, err := bridge.Verify(token + "x"); err == nil {
		t.Fatal("tampered token accepted")
	}
}

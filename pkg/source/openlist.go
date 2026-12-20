package source

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenList struct {
	base  string
	root  string
	token string
	http  *http.Client
}

func NewOpenList(cfg Config) *OpenList {
	tr := &http.Transport{}
	if cfg.SkipTLSVerify {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}
	root := "/"
	if clean, err := CleanPath(cfg.Root); err == nil {
		root = clean
	}
	return &OpenList{base: strings.TrimRight(cfg.URL, "/"), root: root, token: cfg.Token, http: &http.Client{Timeout: 30 * time.Second, Transport: tr}}
}

// resolve maps a virtual source path to the OpenList server path, prefixing
// the configured root directory.
func (o *OpenList) resolve(p string) (string, string, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return "", "", err
	}
	root := strings.Trim(o.root, "/")
	rel := strings.TrimPrefix(clean, "/")
	remote := "/"
	switch {
	case root == "" && rel == "":
		remote = "/"
	case root == "":
		remote = "/" + rel
	case rel == "":
		remote = "/" + root
	default:
		remote = "/" + root + "/" + rel
	}
	return clean, remote, nil
}

func (o *OpenList) Type() string { return "openlist" }

func (o *OpenList) post(ctx context.Context, endpoint string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.base+endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", o.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("openlist %s: HTTP %d: %s", endpoint, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

func (o *OpenList) Test(ctx context.Context) error {
	// /api/me verifies the URL and admin token without requiring any storage
	// to be configured yet (a fresh OpenList returns "storage not found" for
	// /api/fs/list on "/").
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.base+"/api/me", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", o.token)
	req.Header.Set("Accept", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("openlist auth: HTTP %d", resp.StatusCode)
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(&res); err != nil {
		return err
	}
	if res.Code != 200 {
		if res.Message != "" {
			return fmt.Errorf("openlist auth: code %d: %s", res.Code, res.Message)
		}
		return fmt.Errorf("openlist auth: code %d", res.Code)
	}
	return nil
}

func (o *OpenList) getInfo(ctx context.Context, p string) (Entry, string, error) {
	clean, remote, err := o.resolve(p)
	if err != nil {
		return Entry{}, "", err
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Name     string `json:"name"`
			Size     int64  `json:"size"`
			IsDir    bool   `json:"is_dir"`
			Modified string `json:"modified"`
			RawURL   string `json:"raw_url"`
		} `json:"data"`
	}
	if err := o.post(ctx, "/api/fs/get", map[string]any{"path": remote, "password": ""}, &res); err != nil {
		return Entry{}, "", err
	}
	if res.Code != 200 {
		return Entry{}, "", fmt.Errorf("openlist get %s: code %d: %s", remote, res.Code, res.Message)
	}
	mt := int64(0)
	if t, err := time.Parse(time.RFC3339, res.Data.Modified); err == nil {
		mt = formatTime(t)
	}
	name := res.Data.Name
	if name == "" {
		name = clean
	}
	return Entry{Path: clean, Name: name, IsDir: res.Data.IsDir, Size: res.Data.Size, ModTime: mt}, res.Data.RawURL, nil
}

func (o *OpenList) Stat(ctx context.Context, p string) (Entry, error) {
	e, _, err := o.getInfo(ctx, p)
	return e, err
}

func (o *OpenList) ReadDir(ctx context.Context, p string) ([]Entry, error) {
	clean, remote, err := o.resolve(p)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Content []struct {
				Name     string `json:"name"`
				Size     int64  `json:"size"`
				IsDir    bool   `json:"is_dir"`
				Modified string `json:"modified"`
			} `json:"content"`
		} `json:"data"`
	}
	if err := o.post(ctx, "/api/fs/list", map[string]any{"path": remote, "password": "", "page": 1, "per_page": 0, "refresh": false}, &res); err != nil {
		return nil, err
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("openlist list %s: code %d: %s", remote, res.Code, res.Message)
	}
	base := strings.TrimRight(clean, "/")
	out := make([]Entry, 0, len(res.Data.Content))
	for _, it := range res.Data.Content {
		mt := int64(0)
		if t, err := time.Parse(time.RFC3339, it.Modified); err == nil {
			mt = formatTime(t)
		}
		child, err := CleanPath(base + "/" + it.Name)
		if err != nil {
			continue
		}
		out = append(out, Entry{Path: child, Name: it.Name, IsDir: it.IsDir, Size: it.Size, ModTime: mt})
	}
	return out, nil
}

func (o *OpenList) OpenRange(ctx context.Context, p string, offset, length int64) (io.ReadCloser, int64, error) {
	_, raw, err := o.getInfo(ctx, p)
	if err != nil {
		return nil, 0, err
	}
	if raw == "" {
		return nil, 0, errors.New("openlist: empty raw_url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, 0, err
	}
	if length > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, offset+length-1))
	} else if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := o.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		resp.Body.Close()
		return nil, 0, fmt.Errorf("openlist raw get: HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode == 200 && (offset > 0 || length > 0) {
		if offset > 0 {
			if _, err := io.CopyN(io.Discard, resp.Body, offset); err != nil {
				resp.Body.Close()
				return nil, 0, err
			}
		}
		if length > 0 {
			return readCloser{Reader: io.LimitReader(resp.Body, length), Closer: resp.Body}, length, nil
		}
		return resp.Body, -1, nil
	}
	return resp.Body, resp.ContentLength, nil
}

func (o *OpenList) ReadFile(ctx context.Context, p string, maxBytes int64) ([]byte, error) {
	rc, _, err := o.OpenRange(ctx, p, 0, maxBytes)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, maxBytes))
}

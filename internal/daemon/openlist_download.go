package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Managed OpenList download progress (0-100), shown in the settings page.
var openListDownloadPercent atomic.Int32
var openListDownloadActive atomic.Bool

var openListMirrors = []string{
	"https://gh-proxy.com/",
	"https://ghproxy.net/",
	"https://ghfast.top/",
	"https://github.moeyy.xyz/",
	"https://gh-proxy.org/",
}

func mirrorURL(mirror, raw string) string {
	mirror = strings.TrimSpace(mirror)
	if mirror == "" {
		return raw
	}
	if strings.Contains(mirror, "{url}") {
		return strings.ReplaceAll(mirror, "{url}", raw)
	}
	if !strings.HasSuffix(mirror, "/") {
		mirror += "/"
	}
	return mirror + raw
}

// pickDownloadURL probes mirrors and the direct URL concurrently with a tiny
// Range request and returns the fastest working URL.
func pickDownloadURL(ctx context.Context, raw, configuredMirror string) string {
	candidates := []string{}
	seen := map[string]bool{}
	add := func(u string) {
		if u != "" && !seen[u] {
			seen[u] = true
			candidates = append(candidates, u)
		}
	}
	if configuredMirror != "" {
		add(mirrorURL(configuredMirror, raw))
	}
	for _, m := range openListMirrors {
		add(mirrorURL(m, raw))
	}
	add(raw)
	type result struct {
		url string
		dur time.Duration
		ok  bool
	}
	ch := make(chan result, len(candidates))
	for _, u := range candidates {
		u := u
		go func() {
			start := time.Now()
			rctx, cancel := context.WithTimeout(ctx, 4*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(rctx, http.MethodGet, u, nil)
			if err != nil {
				ch <- result{url: u}
				return
			}
			req.Header.Set("Range", "bytes=0-65535")
			req.Header.Set("User-Agent", "MeowFlix")
			resp, err := openListClient(5 * time.Second).Do(req)
			if err != nil {
				ch <- result{url: u}
				return
			}
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
			resp.Body.Close()
			ok := (resp.StatusCode == http.StatusPartialContent || resp.StatusCode == http.StatusOK) && resp.ContentLength != 0
			ch <- result{url: u, dur: time.Since(start), ok: ok}
		}()
	}
	var results []result
	for range candidates {
		results = append(results, <-ch)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].ok != results[j].ok {
			return results[i].ok
		}
		return results[i].dur < results[j].dur
	})
	if len(results) > 0 && results[0].ok {
		return results[0].url
	}
	return raw
}

func probeTotalSize(ctx context.Context, u string) (int64, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, false, err
	}
	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("User-Agent", "MeowFlix")
	resp, err := openListClient(15 * time.Second).Do(req)
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode == http.StatusPartialContent {
		cr := resp.Header.Get("Content-Range")
		if i := strings.LastIndex(cr, "/"); i >= 0 {
			if n, err := strconv.ParseInt(strings.TrimSpace(cr[i+1:]), 10, 64); err == nil && n > 0 {
				return n, true, nil
			}
		}
	}
	if resp.StatusCode == http.StatusOK && resp.ContentLength > 0 {
		// Range ignored: stream normally, no parallel chunks.
		return resp.ContentLength, false, nil
	}
	return 0, false, fmt.Errorf("download probe HTTP %d", resp.StatusCode)
}

type chunkResult struct {
	start, end int64
	err        error
}

// downloadParallel fetches [total] bytes in ranged chunks across workers.
func downloadParallel(ctx context.Context, u string, dest string, total int64) error {
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Truncate(total); err != nil {
		return err
	}
	const pieceSize = 1 << 20 // 1 MiB per request
	workers := 8
	type piece struct{ start, end int64 }
	pctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan piece)
	var done atomic.Int64
	var failed atomic.Bool
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				if pctx.Err() != nil {
					return
				}
				var lastErr error
				ok := false
				for attempt := 0; attempt < 3 && !ok && pctx.Err() == nil; attempt++ {
					if attempt > 0 {
						select {
						case <-ctx.Done():
							return
						case <-time.After(time.Duration(attempt) * 800 * time.Millisecond):
						}
					}
					req, err := http.NewRequestWithContext(pctx, http.MethodGet, u, nil)
					if err != nil {
						lastErr = err
						continue
					}
					req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", p.start, p.end))
					req.Header.Set("User-Agent", "MeowFlix")
					resp, err := openListClient(90 * time.Second).Do(req)
					if err != nil {
						lastErr = err
						continue
					}
					if resp.StatusCode != http.StatusPartialContent {
						resp.Body.Close()
						lastErr = fmt.Errorf("range HTTP %d", resp.StatusCode)
						continue
					}
					buf := make([]byte, p.end-p.start+1)
					_, rerr := io.ReadFull(resp.Body, buf)
					resp.Body.Close()
					if rerr != nil {
						lastErr = rerr
						continue
					}
					if _, werr := f.WriteAt(buf, p.start); werr != nil {
						lastErr = werr
						continue
					}
					off := done.Add(int64(len(buf)))
					if total > 0 {
						pct := int32(off * 100 / total)
						if pct > 99 {
							pct = 99
						}
						openListDownloadPercent.Store(pct)
					}
					ok = true
					lastErr = nil
				}
				if !ok {
					if failed.CompareAndSwap(false, true) {
						select {
						case errCh <- fmt.Errorf("chunk %d-%d: %w", p.start, p.end, lastErr):
						default:
						}
					}
					cancel()
					return
				}
			}
		}()
	}
	for start := int64(0); start < total; start += pieceSize {
		end := start + pieceSize - 1
		if end >= total {
			end = total - 1
		}
		select {
		case jobs <- piece{start: start, end: end}:
		case <-pctx.Done():
			close(jobs)
			wg.Wait()
			select {
			case err := <-errCh:
				return err
			default:
				return pctx.Err()
			}
		}
		if failed.Load() {
			break
		}
	}
	// Drain any remaining channel safely: close and wait; workers exit on
	// failed flag via next loop check? Add explicit done notification.
	close(jobs)
	wg.Wait()
	select {
	case err := <-errCh:
		return err
	default:
	}
	return nil
}

func downloadSingle(ctx context.Context, u, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MeowFlix")
	resp, err := openListClient(10 * time.Minute).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if total > 0 {
				pct := int32(written * 100 / total)
				if pct > 99 {
					pct = 99
				}
				openListDownloadPercent.Store(pct)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	return nil
}

// downloadFileFast downloads url to dest using mirror probing, ranged chunks
// and single-stream fallback.
func downloadFileFast(ctx context.Context, rawURL, dest, configuredMirror string) error {
	openListDownloadPercent.Store(0)
	openListDownloadActive.Store(true)
	defer func() {
		openListDownloadPercent.Store(0)
		openListDownloadActive.Store(false)
	}()
	tried := map[string]bool{}
	var lastErr error
	for attempts := 0; attempts < 3; attempts++ {
		u := pickDownloadURL(ctx, rawURL, configuredMirror)
		if tried[u] {
			u = rawURL
		}
		tried[u] = true
		total, ranged, err := probeTotalSize(ctx, u)
		if err != nil {
			lastErr = err
			continue
		}
		tmp := dest + ".part"
		_ = os.Remove(tmp)
		if ranged && total > 1<<20 {
			err = downloadParallel(ctx, u, tmp, total)
		} else {
			err = downloadSingle(ctx, u, tmp)
		}
		if err == nil {
			if st, serr := os.Stat(tmp); serr != nil || st.Size() == 0 {
				err = errors.New("downloaded file is empty")
			} else if total > 0 && st.Size() != total {
				err = fmt.Errorf("size mismatch: got %d want %d", st.Size(), total)
			}
		}
		if err == nil {
			openListDownloadPercent.Store(100)
			return os.Rename(tmp, dest)
		}
		lastErr = err
		_ = os.Remove(tmp)
	}
	return lastErr
}

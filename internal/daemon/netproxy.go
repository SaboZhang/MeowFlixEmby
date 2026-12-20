package daemon

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	proxyCacheMu   sync.Mutex
	proxyCacheURL  string
	proxyCacheTime time.Time
)

// systemProxyURL returns the Windows system HTTP proxy (HKCU Internet
// Settings), or empty when none is enabled.
func systemProxyURL() string {
	proxyCacheMu.Lock()
	defer proxyCacheMu.Unlock()
	if time.Since(proxyCacheTime) < 15*time.Second {
		return proxyCacheURL
	}
	proxyCacheTime = time.Now()
	proxyCacheURL = ""
	raw := systemProxyRaw()
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// ProxyServer can be "host:port", "http=host:port;https=host:port", or
	// "socks=host:port".
	chosen := raw
	if strings.Contains(raw, "=") {
		chosen = ""
		for _, part := range strings.Split(raw, ";") {
			kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
			if len(kv) != 2 {
				continue
			}
			k := strings.ToLower(strings.TrimSpace(kv[0]))
			v := strings.TrimSpace(kv[1])
			if k == "https" && v != "" {
				chosen = v
				break
			}
			if k == "http" && v != "" && chosen == "" {
				chosen = v
			}
		}
	}
	if chosen == "" {
		return ""
	}
	if !strings.Contains(chosen, "://") {
		chosen = "http://" + chosen
	}
	if u, err := url.Parse(chosen); err == nil && u.Host != "" {
		proxyCacheURL = u.String()
	}
	return proxyCacheURL
}

func openListProxyFunc(req *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(req); err == nil && u != nil {
		return u, nil
	}
	if p := systemProxyURL(); p != "" {
		return url.Parse(p)
	}
	return nil, nil
}

var openListTransport = func() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = openListProxyFunc
	tr.MaxIdleConnsPerHost = 16
	tr.MaxIdleConns = 32
	return tr
}()

func openListClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: openListTransport}
}

// Keep os imported on non-windows builds where systemProxyRaw uses it.
var _ = os.Getenv

package proxy

import (
    "crypto/tls"
    "net/http"
    "net/http/httputil"
    "net/url"
    "sync"
    "time"
)

type ReverseProxy struct {
    backends []*url.URL
    mu       sync.Mutex
    current  int
    client   *http.Client
}

func NewReverseProxy(targets []string) *ReverseProxy {
    var backends []*url.URL
    for _, t := range targets {
        u, _ := url.Parse(t)
        backends = append(backends, u)
    }
    return &ReverseProxy{
        backends: backends,
        client: &http.Client{
            Transport: &http.Transport{
                TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
                IdleConnTimeout: 90 * time.Second,
            },
            Timeout: 30 * time.Second,
        },
    }
}

func (rp *ReverseProxy) next() *url.URL {
    rp.mu.Lock()
    defer rp.mu.Unlock()
    b := rp.backends[rp.current%len(rp.backends)]
    rp.current++
    return b
}

func (rp *ReverseProxy) Handler() http.Handler {
    return &httputil.ReverseProxy{
        Director: func(req *http.Request) {
            target := rp.next()
            req.URL.Scheme = target.Scheme
            req.URL.Host = target.Host
            req.Host = target.Host
        },
        Transport: rp.client.Transport,
    }
}

package probe

import (
  "context"
  "crypto/tls"
  "io"
  "net"
  "net/http"
  "net/url"
  "strings"
  "time"
)

type NetworkProbe struct {
  URL string
}

type NetworkResult struct {
  Result
  Hostname      string
  DNSReachable  bool
  TCPReachable  bool
  HTTPReachable bool
  StatusCode    int
}

var dialTimeout = 5 * time.Second
var httpTimeout = 10 * time.Second

// HTTPTimeout is exported for use by other packages that need a consistent
// timeout for outbound HTTP probes.
var HTTPTimeout = httpTimeout

// TestDialContext and TestHTTPDo may be set by tests to intercept outbound
// network calls. Both must be nil in production.
var TestDialContext func(ctx context.Context, network, address string) (net.Conn, error)
var TestHTTPDo func(req *http.Request) (*http.Response, error)

func (p NetworkProbe) Run(ctx context.Context) NetworkResult {
  r := NetworkResult{Result: Result{Target: p.URL}}

  target, err := url.Parse(p.URL)
  if err != nil {
    r.Status = StatusError
    r.Detail = err.Error()
    return r
  }
  r.Hostname = target.Hostname()

  dialFn := TestDialContext
  if dialFn == nil {
    d := &net.Dialer{Timeout: dialTimeout}
    dialFn = d.DialContext
  }
  conn, err := dialFn(ctx, "tcp", net.JoinHostPort(target.Hostname(), portOrDefault(target)))
  if err != nil {
    r.Status = StatusMissing
    r.Detail = err.Error()
    return r
  }
  r.DNSReachable = true
  r.TCPReachable = true
  _ = conn.Close()

  req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.URL, nil)
  var resp *http.Response
  if TestHTTPDo != nil {
    resp, err = TestHTTPDo(req)
  } else {
    client := &http.Client{
      Timeout: httpTimeout,
      Transport: &http.Transport{
        TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
      },
    }
    resp, err = client.Do(req)
  }
  if err != nil {
    r.Status = StatusError
    r.Detail = err.Error()
    return r
  }
  defer resp.Body.Close()
  _, _ = io.Copy(io.Discard, resp.Body)

  r.HTTPReachable = true
  r.StatusCode = resp.StatusCode
  r.Status = StatusOK
  return r
}

func portOrDefault(u *url.URL) string {
  if p := u.Port(); p != "" {
    return p
  }
  if strings.ToLower(u.Scheme) == "http" {
    return "80"
  }
  return "443"
}

package proxy

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/proxy"
	"proxy-pool/config"
	"proxy-pool/storage"
)

type Server struct {
	storage *storage.Storage
	cfg     *config.Config
	sticky  *stickyStore
}

func New(s *storage.Storage, cfg *config.Config) *Server {
	return &Server{storage: s, cfg: cfg, sticky: newStickyStore()}
}

func (s *Server) Start() error {
	log.Printf("proxy server listening on %s", s.cfg.ProxyPort)
	return http.ListenAndServe(s.cfg.ProxyPort, s)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.handleTunnel(w, r)
		return
	}
	s.handleHTTP(w, r)
}

func (s *Server) handleHTTP(w http.ResponseWriter, r *http.Request) {
	filter := requestFilter(r)
	stickyKey := clientKey(r.RemoteAddr)
	for attempt := 0; attempt <= s.cfg.MaxRetry; attempt++ {
		proxy, err := s.nextProxy(r, &filter)
		if err != nil {
			http.Error(w, "no available proxy", http.StatusServiceUnavailable)
			return
		}
		filter.Exclude = append(filter.Exclude, proxy.Address)
		if s.forwardHTTP(w, r, proxy) {
			s.sticky.set(stickyKey, *proxy)
			return
		}
		s.sticky.delete(stickyKey)
		clearPinnedProxy(&filter)
	}
	http.Error(w, "all proxies failed", http.StatusBadGateway)
}

func (s *Server) handleTunnel(w http.ResponseWriter, r *http.Request) {
	filter := requestFilter(r)
	stickyKey := clientKey(r.RemoteAddr)
	for attempt := 0; attempt <= s.cfg.MaxRetry; attempt++ {
		proxy, err := s.nextProxy(r, &filter)
		if err != nil {
			http.Error(w, "no available proxy", http.StatusServiceUnavailable)
			return
		}
		filter.Exclude = append(filter.Exclude, proxy.Address)
		if s.openTunnel(w, r, proxy) {
			s.sticky.set(stickyKey, *proxy)
			return
		}
		s.sticky.delete(stickyKey)
		clearPinnedProxy(&filter)
	}
	http.Error(w, "all proxies failed", http.StatusBadGateway)
}

func (s *Server) nextProxy(r *http.Request, filter *storage.Filter) (*storage.Proxy, error) {
	if !requestRandom(r) && !hasPinnedProxy(*filter) {
		if proxy, ok := s.stickyProxy(clientKey(r.RemoteAddr), *filter); ok {
			return proxy, nil
		}
	}

	proxy, err := s.storage.Random(*filter)
	if err == nil {
		return proxy, nil
	}
	if !hasPinnedProxy(*filter) {
		return nil, err
	}
	clearPinnedProxy(filter)
	return s.storage.Random(*filter)
}

func (s *Server) stickyProxy(key string, filter storage.Filter) (*storage.Proxy, bool) {
	entry, ok := s.sticky.get(key)
	if !ok {
		return nil, false
	}
	filter.PinnedAddress = entry.address
	filter.Protocol = entry.protocol
	proxy, err := s.storage.Random(filter)
	if err != nil {
		s.sticky.delete(key)
		return nil, false
	}
	return proxy, true
}

func hasPinnedProxy(filter storage.Filter) bool {
	return filter.PinnedAddress != "" || filter.PinnedHost != ""
}

func clearPinnedProxy(filter *storage.Filter) {
	filter.PinnedAddress = ""
	filter.PinnedHost = ""
}

func (s *Server) forwardHTTP(w http.ResponseWriter, r *http.Request, upstream *storage.Proxy) bool {
	client, err := s.buildClient(upstream)
	if err != nil {
		s.storage.DeleteProxy(*upstream)
		return false
	}

	req, err := cloneProxyRequest(r)
	if err != nil {
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[proxy] %s via %s failed, removing", r.RequestURI, upstream.Address)
		s.storage.DeleteProxy(*upstream)
		return false
	}
	defer resp.Body.Close()

	copyResponse(w, resp)
	logProxyResult(r.RequestURI, upstream, resp.StatusCode)
	return true
}

func (s *Server) openTunnel(w http.ResponseWriter, r *http.Request, upstream *storage.Proxy) bool {
	conn, err := s.dialViaProxy(upstream, r.Host)
	if err != nil {
		log.Printf("[tunnel] dial %s via %s failed, removing", r.Host, upstream.Address)
		s.storage.DeleteProxy(*upstream)
		return false
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		conn.Close()
		http.Error(w, "hijack not supported", http.StatusInternalServerError)
		return true
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		conn.Close()
		return true
	}

	fmt.Fprintf(clientConn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	log.Printf("[tunnel] %s via %s established", r.Host, upstream.Address)

	go transfer(conn, clientConn)
	go transfer(clientConn, conn)
	return true
}

func (s *Server) dialViaProxy(p *storage.Proxy, host string) (net.Conn, error) {
	timeout := time.Duration(s.cfg.ValidateTimeout) * time.Second
	switch p.Protocol {
	case "http":
		return dialHTTPProxy(p.Address, host, timeout)
	case "socks5":
		dialer, err := proxy.SOCKS5("tcp", p.Address, nil, proxy.Direct)
		if err != nil {
			return nil, err
		}
		return dialer.Dial("tcp", host)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", p.Protocol)
	}
}

func dialHTTPProxy(address, host string, timeout time.Duration) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", host, host)
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if n < 12 {
		conn.Close()
		return nil, fmt.Errorf("short response from proxy")
	}
	return conn, nil
}

func (s *Server) buildClient(p *storage.Proxy) (*http.Client, error) {
	timeout := time.Duration(s.cfg.ValidateTimeout) * time.Second
	switch p.Protocol {
	case "http":
		proxyURL, err := url.Parse(fmt.Sprintf("http://%s", p.Address))
		if err != nil {
			return nil, err
		}
		return &http.Client{
			Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
			Timeout:   timeout,
		}, nil
	case "socks5":
		dialer, err := proxy.SOCKS5("tcp", p.Address, nil, proxy.Direct)
		if err != nil {
			return nil, err
		}
		return &http.Client{
			Transport: &http.Transport{Dial: dialer.Dial},
			Timeout:   timeout,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", p.Protocol)
	}
}

func cloneProxyRequest(r *http.Request) (*http.Request, error) {
	req, err := http.NewRequest(r.Method, r.URL.String(), r.Body)
	if err != nil {
		return nil, err
	}
	req.Header = r.Header.Clone()
	req.Header.Del("Proxy-Connection")
	removeSelectionHeaders(req.Header)
	return req, nil
}

func copyResponse(w http.ResponseWriter, resp *http.Response) {
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func logProxyResult(uri string, upstream *storage.Proxy, statusCode int) {
	if statusCode == http.StatusTooManyRequests {
		log.Printf("[proxy] ⚠️  429 %s via %s (protocol=%s country=%s)",
			uri, upstream.Address, upstream.Protocol, upstream.Country)
		return
	}
	log.Printf("[proxy] %s via %s -> %d (protocol=%s country=%s)",
		uri, upstream.Address, statusCode, upstream.Protocol, upstream.Country)
}

func transfer(dst io.WriteCloser, src io.ReadCloser) {
	defer dst.Close()
	defer src.Close()
	io.Copy(dst, src)
}

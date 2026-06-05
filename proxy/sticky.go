package proxy

import (
	"net"
	"strings"
	"sync"
	"time"

	"proxy-pool/storage"
)

const stickyTTL = 30 * time.Minute

type stickyEntry struct {
	address   string
	protocol  string
	expiresAt time.Time
}

type stickyStore struct {
	mu    sync.Mutex
	items map[string]stickyEntry
}

func newStickyStore() *stickyStore {
	return &stickyStore{items: make(map[string]stickyEntry)}
}

func (s *stickyStore) get(key string) (stickyEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.items[key]
	if !ok {
		return stickyEntry{}, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(s.items, key)
		return stickyEntry{}, false
	}
	return entry, true
}

func (s *stickyStore) set(key string, proxy storage.Proxy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = stickyEntry{
		address:   proxy.Address,
		protocol:  proxy.Protocol,
		expiresAt: time.Now().Add(stickyTTL),
	}
}

func (s *stickyStore) delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, key)
}

func clientKey(remoteAddr string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err != nil {
		return strings.TrimSpace(remoteAddr)
	}
	return host
}

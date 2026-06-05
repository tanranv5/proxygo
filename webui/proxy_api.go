package webui

import (
	"encoding/json"
	"net/http"

	"proxy-pool/storage"
)

func (s *Server) apiStats(w http.ResponseWriter, r *http.Request) {
	filter := proxyFilter(r)
	total, _ := s.storage.CountFiltered(filter)
	httpCount, _ := s.storage.CountByProtocolFiltered("http", filter)
	socks5Count, _ := s.storage.CountByProtocolFiltered("socks5", filter)
	jsonOK(w, map[string]interface{}{
		"total":  total,
		"http":   httpCount,
		"socks5": socks5Count,
		"port":   s.cfg.ProxyPort,
	})
}

func (s *Server) apiProxies(w http.ResponseWriter, r *http.Request) {
	proxies, err := s.storage.List(proxyFilter(r))
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, proxies)
}

func (s *Server) apiProxyAddresses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filter := proxyFilter(r)
	filter.Address = requestPinnedAddress(r)
	filter.Limit = requestCount(r)

	addresses, err := s.storage.Addresses(filter)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if requestFormat(r) == "txt" {
		writeTextList(w, addresses)
		return
	}
	jsonOK(w, map[string]interface{}{
		"count":     len(addresses),
		"addresses": addresses,
	})
}

func (s *Server) apiRandomProxy(w http.ResponseWriter, r *http.Request) {
	proxy, err := s.storage.Random(proxyFilter(r))
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	jsonOK(w, proxy)
}

func (s *Server) apiDeleteProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Address == "" {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := s.storage.DeleteByAddress(req.Address); err != nil {
		jsonError(w, "delete error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, map[string]string{"status": "deleted"})
}

func (s *Server) apiFetch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	go s.fetchTrigger(requestCountry(r))
	jsonOK(w, map[string]string{"status": "fetch started"})
}

func proxyFilter(r *http.Request) storage.Filter {
	filter := storage.RuntimeFilter(
		normalizeProtocol(r.URL.Query().Get("protocol")),
		requestCountry(r),
	)
	filter.PinnedAddress = requestPinnedAddress(r)
	filter.PinnedHost = requestPinnedIP(r)
	return filter
}

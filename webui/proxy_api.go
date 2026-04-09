package webui

import (
	"encoding/json"
	"net/http"

	"proxy-pool/storage"
)

func (s *Server) apiStats(w http.ResponseWriter, r *http.Request) {
	total, _ := s.storage.Count()
	httpCount, _ := s.storage.CountByProtocol("http")
	socks5Count, _ := s.storage.CountByProtocol("socks5")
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
	filter.Address = r.URL.Query().Get("address")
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
	return storage.Filter{
		Protocol: normalizeProtocol(r.URL.Query().Get("protocol")),
		Country:  requestCountry(r),
	}
}

package webui

import (
	"net/http"
	"strconv"
	"strings"
)

const defaultExportFormat = "json"

func requestCountry(r *http.Request) string {
	country := r.URL.Query().Get("country")
	if country == "" {
		country = r.URL.Query().Get("region")
	}
	return strings.ToUpper(strings.TrimSpace(country))
}

func normalizeProtocol(protocol string) string {
	value := strings.ToLower(strings.TrimSpace(protocol))
	if value == "https" {
		return "http"
	}
	return value
}

func requestCount(r *http.Request) int {
	raw := strings.TrimSpace(r.URL.Query().Get("count"))
	if raw == "" {
		raw = strings.TrimSpace(r.URL.Query().Get("limit"))
	}
	if raw == "" {
		return 0
	}
	count, err := strconv.Atoi(raw)
	if err != nil || count < 0 {
		return 0
	}
	return count
}

func requestFormat(r *http.Request) string {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		return defaultExportFormat
	}
	return format
}

func requestPinnedAddress(r *http.Request) string {
	return strings.TrimSpace(r.URL.Query().Get("address"))
}

func requestPinnedIP(r *http.Request) string {
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	if ip != "" {
		return ip
	}
	address := requestPinnedAddress(r)
	if address == "" {
		return ""
	}
	if idx := strings.Index(address, ":"); idx > 0 {
		return address[:idx]
	}
	return address
}

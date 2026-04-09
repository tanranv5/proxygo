package proxy

import (
	"net/http"
	"strings"

	"proxy-pool/storage"
)

const (
	headerProxyCountry  = "X-Proxy-Country"
	headerProxyRegion   = "X-Proxy-Region"
	headerProxyProtocol = "X-Proxy-Protocol"
)

func requestFilter(r *http.Request) storage.Filter {
	return storage.Filter{
		Protocol: normalizeProtocol(r.Header.Get(headerProxyProtocol)),
		Country:  requestCountry(r),
	}
}

func requestCountry(r *http.Request) string {
	country := r.Header.Get(headerProxyCountry)
	if country == "" {
		country = r.Header.Get(headerProxyRegion)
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

func removeSelectionHeaders(header http.Header) {
	header.Del(headerProxyCountry)
	header.Del(headerProxyRegion)
	header.Del(headerProxyProtocol)
}

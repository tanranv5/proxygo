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
	headerProxyAddress  = "X-Proxy-Address"
	headerProxyIP       = "X-Proxy-IP"
	headerProxyRandom   = "X-Proxy-Random"
)

func requestFilter(r *http.Request) storage.Filter {
	filter := storage.RuntimeFilter(
		normalizeProtocol(r.Header.Get(headerProxyProtocol)),
		requestCountry(r),
	)
	filter.PinnedAddress = strings.TrimSpace(r.Header.Get(headerProxyAddress))
	filter.PinnedHost = strings.TrimSpace(r.Header.Get(headerProxyIP))
	return filter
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
	header.Del(headerProxyAddress)
	header.Del(headerProxyIP)
	header.Del(headerProxyRandom)
}

func requestRandom(r *http.Request) bool {
	value := strings.ToLower(strings.TrimSpace(r.Header.Get(headerProxyRandom)))
	return value == "1" || value == "true" || value == "yes"
}

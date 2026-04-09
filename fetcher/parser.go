package fetcher

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"strings"

	"proxy-pool/storage"
)

type charlesPayload struct {
	Data []charlesProxy `json:"data"`
}

type charlesProxy struct {
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Country  string `json:"country"`
}

type proxiflyProxy struct {
	Protocol    string `json:"protocol"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
	Geolocation struct {
		Country string `json:"country"`
	} `json:"geolocation"`
}

func parseSource(r io.Reader, source Source) ([]storage.Proxy, error) {
	switch source.Format {
	case formatCharles:
		return parseCharlesJSON(r, source)
	case formatProxifly:
		return parseProxiflyJSON(r, source)
	default:
		return parseTextList(r, source)
	}
}

func parseTextList(r io.Reader, source Source) ([]storage.Proxy, error) {
	scanner := bufio.NewScanner(r)
	proxies := make([]storage.Proxy, 0)

	for scanner.Scan() {
		proxy, ok := proxyFromLine(scanner.Text(), source)
		if !ok {
			continue
		}
		proxies = append(proxies, proxy)
	}
	return proxies, scanner.Err()
}

func parseCharlesJSON(r io.Reader, source Source) ([]storage.Proxy, error) {
	var payload charlesPayload
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, err
	}

	proxies := make([]storage.Proxy, 0, len(payload.Data))
	for _, entry := range payload.Data {
		address := joinAddress(entry.IP, entry.Port)
		for _, token := range strings.Split(entry.Protocol, ",") {
			proxy, ok := newProxy(address, token, entry.Country, source.Name)
			if !ok {
				continue
			}
			proxies = append(proxies, proxy)
		}
	}
	return proxies, nil
}

func parseProxiflyJSON(r io.Reader, source Source) ([]storage.Proxy, error) {
	var payload []proxiflyProxy
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, err
	}

	proxies := make([]storage.Proxy, 0, len(payload))
	for _, entry := range payload {
		address := joinAddress(entry.IP, entry.Port)
		proxy, ok := newProxy(address, entry.Protocol, entry.Geolocation.Country, source.Name)
		if !ok {
			continue
		}
		proxies = append(proxies, proxy)
	}
	return proxies, nil
}

func proxyFromLine(line string, source Source) (storage.Proxy, bool) {
	value := strings.TrimSpace(line)
	if value == "" || strings.HasPrefix(value, "#") {
		return storage.Proxy{}, false
	}

	protocol := source.Protocol
	address := value
	if idx := strings.Index(value, "://"); idx >= 0 {
		protocol = value[:idx]
		address = value[idx+3:]
	}
	return newProxy(address, protocol, source.Country, source.Name)
}

func newProxy(address, protocol, country, source string) (storage.Proxy, bool) {
	normalizedProtocol := normalizeProtocol(protocol)
	if normalizedProtocol == "" || !validAddress(address) {
		return storage.Proxy{}, false
	}

	return storage.Proxy{
		Address:  address,
		Protocol: normalizedProtocol,
		Country:  normalizeCountry(country),
		Source:   source,
	}, true
}

func normalizeProtocol(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "http", "https":
		return "http"
	case "socks5":
		return "socks5"
	default:
		return ""
	}
}

func validAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	return err == nil && host != "" && port != ""
}

func joinAddress(ip string, port int) string {
	return net.JoinHostPort(strings.TrimSpace(ip), strconv.Itoa(port))
}

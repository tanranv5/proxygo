package fetcher

import (
	"fmt"
	"strings"
)

type SourceFormat string

const (
	formatText     SourceFormat = "text"
	formatCharles  SourceFormat = "charles"
	formatProxifly SourceFormat = "proxifly"
)

type Source struct {
	Name     string
	URL      string
	Format   SourceFormat
	Protocol string
	Country  string
}

var globalSources = []Source{
	{
		Name:   "CharlesPikachu/freeproxy",
		URL:    "https://raw.githubusercontent.com/CharlesPikachu/freeproxy/master/proxies.json",
		Format: formatCharles,
	},
	{
		Name:   "proxifly/free-proxy-list",
		URL:    "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/all/data.json",
		Format: formatProxifly,
	},
	{
		Name:   "iplocate/free-proxy-list",
		URL:    "https://raw.githubusercontent.com/iplocate/free-proxy-list/main/all-proxies.txt",
		Format: formatText,
	},
	{
		Name:     "TheSpeedX/PROXY-List http",
		URL:      "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt",
		Format:   formatText,
		Protocol: "http",
	},
	{
		Name:     "TheSpeedX/PROXY-List socks5",
		URL:      "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks5.txt",
		Format:   formatText,
		Protocol: "socks5",
	},
	{
		Name:     "Thordata/awesome-free-proxy-list http",
		URL:      "https://raw.githubusercontent.com/Thordata/awesome-free-proxy-list/main/proxies/http.txt",
		Format:   formatText,
		Protocol: "http",
	},
	{
		Name:     "Thordata/awesome-free-proxy-list socks5",
		URL:      "https://raw.githubusercontent.com/Thordata/awesome-free-proxy-list/main/proxies/socks5.txt",
		Format:   formatText,
		Protocol: "socks5",
	},
}

var metadataSources = []Source{
	{
		Name:   "CharlesPikachu/freeproxy",
		URL:    "https://raw.githubusercontent.com/CharlesPikachu/freeproxy/master/proxies.json",
		Format: formatCharles,
	},
	{
		Name:   "proxifly/free-proxy-list",
		URL:    "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/all/data.json",
		Format: formatProxifly,
	},
}

func buildSources(country string) []Source {
	normalizedCountry := normalizeCountry(country)
	if normalizedCountry == "" {
		return append([]Source(nil), globalSources...)
	}

	sources := append([]Source(nil), metadataSources...)
	sources = append(sources, Source{
		Name:    "iplocate/free-proxy-list " + normalizedCountry,
		URL:     fmt.Sprintf("https://raw.githubusercontent.com/iplocate/free-proxy-list/main/countries/%s/proxies.txt", normalizedCountry),
		Format:  formatText,
		Country: normalizedCountry,
	})
	return sources
}

func normalizeCountry(country string) string {
	return strings.ToUpper(strings.TrimSpace(country))
}

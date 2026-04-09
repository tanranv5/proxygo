package fetcher

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"proxy-pool/storage"
)

const clientTimeout = 30 * time.Second

type Request struct {
	Country string
}

type Fetcher struct {
	client *http.Client
}

func New() *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: clientTimeout},
	}
}

func (f *Fetcher) Fetch(req Request) ([]storage.Proxy, error) {
	country := normalizeCountry(req.Country)
	sources := buildSources(country)
	type result struct {
		source  Source
		proxies []storage.Proxy
		err     error
	}

	ch := make(chan result, len(sources))
	for _, source := range sources {
		go func(src Source) {
			proxies, err := f.fetchFromSource(src)
			ch <- result{source: src, proxies: proxies, err: err}
		}(source)
	}

	all := make([]storage.Proxy, 0)
	seen := make(map[string]bool)
	for range sources {
		res := <-ch
		if res.err != nil {
			log.Printf("fetch %s error: %v", res.source.Name, res.err)
			continue
		}
		proxies := dedupeProxies(filterByCountry(res.proxies, country), seen)
		log.Printf("fetched %d proxies from %s", len(proxies), res.source.Name)
		all = append(all, proxies...)
	}

	if len(all) == 0 {
		return nil, fmt.Errorf("no proxies fetched")
	}
	log.Printf("total fetched: %d proxies (deduped)", len(all))
	return all, nil
}

func (f *Fetcher) fetchFromSource(source Source) ([]storage.Proxy, error) {
	resp, err := f.client.Get(source.URL)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", source.URL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, source.URL)
	}
	return parseSource(resp.Body, source)
}

func dedupeProxies(proxies []storage.Proxy, seen map[string]bool) []storage.Proxy {
	deduped := make([]storage.Proxy, 0, len(proxies))
	for _, proxy := range proxies {
		key := proxy.Protocol + "|" + proxy.Address
		if seen[key] {
			continue
		}
		seen[key] = true
		deduped = append(deduped, proxy)
	}
	return deduped
}

func filterByCountry(proxies []storage.Proxy, country string) []storage.Proxy {
	if country == "" {
		return proxies
	}

	filtered := make([]storage.Proxy, 0, len(proxies))
	for _, proxy := range proxies {
		if proxy.Country == country {
			filtered = append(filtered, proxy)
		}
	}
	return filtered
}

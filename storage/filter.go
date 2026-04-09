package storage

const DefaultExcludedCountry = "CN"

func RuntimeFilter(protocol, country string) Filter {
	filter := Filter{
		Protocol: protocol,
		Country:  country,
	}
	if country == "" {
		filter.ExcludeCountry = DefaultExcludedCountry
	}
	return filter
}

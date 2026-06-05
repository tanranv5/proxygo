package storage

import (
	"database/sql"
	"fmt"
	"strings"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func (s *Storage) List(filter Filter) ([]Proxy, error) {
	query, args := buildListQuery(filter)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proxies []Proxy
	for rows.Next() {
		proxy, err := scanProxy(rows)
		if err != nil {
			return nil, err
		}
		proxies = append(proxies, proxy)
	}
	return proxies, rows.Err()
}

func (s *Storage) Random(filter Filter) (*Proxy, error) {
	query, args := buildRandomQuery(filter)
	row := s.db.QueryRow(query, args...)

	proxy, err := scanProxy(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no available proxy")
	}
	if err != nil {
		return nil, err
	}
	return &proxy, nil
}

func (s *Storage) Addresses(filter Filter) ([]string, error) {
	query, args := buildAddressQuery(filter)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []string
	for rows.Next() {
		var address string
		if err := rows.Scan(&address); err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}
	return addresses, rows.Err()
}

func (s *Storage) CountFiltered(filter Filter) (int, error) {
	return countQuery(s.db, filter)
}

func (s *Storage) CountByProtocolFiltered(protocol string, filter Filter) (int, error) {
	filter.Protocol = protocol
	return countQuery(s.db, filter)
}

func buildListQuery(filter Filter) (string, []any) {
	return buildProxyQuery(filter, "ORDER BY created_at DESC"+limitClause(filter.Limit))
}

func buildRandomQuery(filter Filter) (string, []any) {
	return buildProxyQuery(filter, "ORDER BY RANDOM() LIMIT 1")
}

func buildAddressQuery(filter Filter) (string, []any) {
	clauses, args := buildWhereClauses(filter)
	query := `SELECT DISTINCT address FROM proxies WHERE ` +
		strings.Join(clauses, " AND ") +
		` ORDER BY address ASC` +
		limitClause(filter.Limit)
	return query, args
}

func buildProxyQuery(filter Filter, suffix string) (string, []any) {
	clauses, args := buildWhereClauses(filter)
	query := `SELECT id, address, protocol, country, source, fail_count, last_check, created_at
		FROM proxies WHERE ` + strings.Join(clauses, " AND ") + ` ` + suffix
	return query, args
}

func buildCountQuery(filter Filter) (string, []any) {
	clauses, args := buildWhereClauses(filter)
	query := `SELECT COUNT(*) FROM proxies WHERE ` + strings.Join(clauses, " AND ")
	return query, args
}

func buildWhereClauses(filter Filter) ([]string, []any) {
	clauses := []string{"fail_count < ?"}
	args := []any{availableFailCount}

	if address := strings.TrimSpace(filter.PinnedAddress); address != "" {
		clauses = append(clauses, "address = ?")
		args = append(args, address)
	}
	if host := strings.TrimSpace(filter.PinnedHost); host != "" {
		clauses = append(clauses, "substr(address, 1, instr(address, ':') - 1) = ?")
		args = append(args, host)
	}

	if filter.Protocol != "" {
		clauses = append(clauses, "protocol = ?")
		args = append(args, filter.Protocol)
	}
	if filter.Country != "" {
		clauses = append(clauses, "country = ?")
		args = append(args, filter.Country)
	}
	if filter.ExcludeCountry != "" {
		clauses = append(clauses, "country <> ?")
		args = append(args, filter.ExcludeCountry)
	}
	if address := strings.TrimSpace(filter.Address); address != "" {
		clauses = append(clauses, "address LIKE ?")
		args = append(args, "%"+address+"%")
	}
	if len(filter.Exclude) > 0 {
		clauses = append(clauses, excludeClause(len(filter.Exclude)))
		for _, address := range filter.Exclude {
			args = append(args, address)
		}
	}
	return clauses, args
}

func countQuery(db *sql.DB, filter Filter) (int, error) {
	query, args := buildCountQuery(filter)
	var count int
	err := db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func limitClause(limit int) string {
	if limit <= 0 {
		return ""
	}
	return fmt.Sprintf(" LIMIT %d", limit)
}

func excludeClause(size int) string {
	placeholders := strings.TrimRight(strings.Repeat("?,", size), ",")
	return "address NOT IN (" + placeholders + ")"
}

func scanProxy(scanner rowScanner) (Proxy, error) {
	var (
		proxy     Proxy
		lastCheck sql.NullTime
	)

	err := scanner.Scan(
		&proxy.ID,
		&proxy.Address,
		&proxy.Protocol,
		&proxy.Country,
		&proxy.Source,
		&proxy.FailCount,
		&lastCheck,
		&proxy.CreatedAt,
	)
	if err != nil {
		return Proxy{}, err
	}
	if lastCheck.Valid {
		proxy.LastCheck = lastCheck.Time
	}
	return proxy, nil
}

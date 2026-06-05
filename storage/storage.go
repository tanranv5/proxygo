package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const availableFailCount = 3

type Proxy struct {
	ID        int64
	Address   string
	Protocol  string
	Country   string
	Source    string
	FailCount int
	LastCheck time.Time
	CreatedAt time.Time
}

type Filter struct {
	Protocol       string
	Country        string
	ExcludeCountry string
	PinnedAddress  string
	PinnedHost     string
	Address        string
	Limit          int
	Exclude        []string
}

type Storage struct {
	db *sql.DB
}

func New(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(1)

	s := &Storage{db: db}
	if err := s.initSchema(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Storage) SaveProxy(p Proxy) error {
	_, err := s.db.Exec(
		saveProxySQL,
		p.Address,
		p.Protocol,
		p.Country,
		p.Source,
	)
	return err
}

func (s *Storage) DeleteProxy(p Proxy) error {
	_, err := s.db.Exec(
		`DELETE FROM proxies WHERE address = ? AND protocol = ?`,
		p.Address,
		p.Protocol,
	)
	return err
}

func (s *Storage) DeleteByAddress(address string) error {
	_, err := s.db.Exec(`DELETE FROM proxies WHERE address = ?`, address)
	return err
}

func (s *Storage) Count() (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM proxies WHERE fail_count < ?`,
		availableFailCount,
	).Scan(&count)
	return count, err
}

func (s *Storage) CountByProtocol(protocol string) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM proxies WHERE fail_count < ? AND protocol = ?`,
		availableFailCount,
		protocol,
	).Scan(&count)
	return count, err
}

func (s *Storage) Close() error {
	return s.db.Close()
}

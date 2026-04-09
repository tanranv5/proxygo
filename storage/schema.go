package storage

import (
	"database/sql"
	"fmt"
	"strings"
)

const (
	createProxiesTableSQL = `
		CREATE TABLE proxies (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			address    TEXT NOT NULL,
			protocol   TEXT NOT NULL,
			country    TEXT NOT NULL DEFAULT '',
			source     TEXT NOT NULL DEFAULT '',
			fail_count INTEGER NOT NULL DEFAULT 0,
			last_check DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(address, protocol)
		)
	`
	saveProxySQL = `
		INSERT INTO proxies (address, protocol, country, source)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(address, protocol) DO UPDATE SET
			country = CASE
				WHEN excluded.country <> '' THEN excluded.country
				ELSE proxies.country
			END,
			source = CASE
				WHEN excluded.source <> '' THEN excluded.source
				ELSE proxies.source
			END
	`
)

func (s *Storage) initSchema() error {
	exists, err := tableExists(s.db, "proxies")
	if err != nil {
		return err
	}
	if !exists {
		_, err = s.db.Exec(createProxiesTableSQL)
		return err
	}

	currentSQL, err := tableSQL(s.db, "proxies")
	if err != nil {
		return err
	}
	if schemaMatches(currentSQL) {
		return nil
	}
	return migrateProxyTable(s.db)
}

func tableExists(db *sql.DB, tableName string) (bool, error) {
	var count int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
		tableName,
	).Scan(&count)
	return count == 1, err
}

func tableSQL(db *sql.DB, tableName string) (string, error) {
	var sqlText string
	err := db.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = ?`,
		tableName,
	).Scan(&sqlText)
	if err != nil {
		return "", err
	}
	return sqlText, nil
}

func schemaMatches(sqlText string) bool {
	normalized := strings.ToLower(strings.Join(strings.Fields(sqlText), ""))
	return strings.Contains(normalized, "countrytextnotnulldefault''") &&
		strings.Contains(normalized, "sourcetextnotnulldefault''") &&
		strings.Contains(normalized, "unique(address,protocol)")
}

func migrateProxyTable(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	if err := recreateProxyTable(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func recreateProxyTable(tx *sql.Tx) error {
	columns, err := tableColumns(tx, "proxies")
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`DROP TABLE IF EXISTS proxies_new`); err != nil {
		return err
	}
	if _, err := tx.Exec(createTempProxyTableSQL()); err != nil {
		return err
	}
	if _, err := tx.Exec(copyProxyDataSQL(columns)); err != nil {
		return err
	}
	if _, err := tx.Exec(`DROP TABLE proxies`); err != nil {
		return err
	}
	_, err = tx.Exec(`ALTER TABLE proxies_new RENAME TO proxies`)
	return err
}

func tableColumns(tx *sql.Tx, tableName string) (map[string]bool, error) {
	rows, err := tx.Query(`PRAGMA table_info(` + tableName + `)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &pk); err != nil {
			return nil, err
		}
		columns[name] = true
	}
	return columns, rows.Err()
}

func createTempProxyTableSQL() string {
	return strings.Replace(createProxiesTableSQL, "proxies", "proxies_new", 1)
}

func copyProxyDataSQL(columns map[string]bool) string {
	countryExpr := `''`
	sourceExpr := `''`
	if columns["country"] {
		countryExpr = "country"
	}
	if columns["source"] {
		sourceExpr = "source"
	}

	return fmt.Sprintf(`
		INSERT OR IGNORE INTO proxies_new (
			id, address, protocol, country, source, fail_count, last_check, created_at
		)
		SELECT
			id, address, protocol, %s, %s, fail_count, last_check, created_at
		FROM proxies
	`, countryExpr, sourceExpr)
}

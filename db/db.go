package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/starefossen/falcon-watcher/parser"
)

type Database struct {
	db *sql.DB
}

// InitDB connects to the SQLite database and ensures the table exists
func InitDB(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS falcon_stats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		auth_exec_count INTEGER,
		kills INTEGER,
		files_scanned INTEGER,
		pr2_events_1m INTEGER
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	// Seamlessly add new columns if they don't exist
	alterQueries := []string{
		"ALTER TABLE falcon_stats ADD COLUMN cpu_usage REAL DEFAULT 0;",
		"ALTER TABLE falcon_stats ADD COLUMN memory_rss INTEGER DEFAULT 0;",
		"ALTER TABLE falcon_stats ADD COLUMN es_drops INTEGER DEFAULT 0;",
		"ALTER TABLE falcon_stats ADD COLUMN network_connections INTEGER DEFAULT 0;",
	}
	for _, q := range alterQueries {
		_, _ = db.Exec(q) // Ignore errors (will fail if column already exists)
	}

	return &Database{db: db}, nil
}

// InsertStats inserts a new record into the database
func (d *Database) InsertStats(stats parser.FalconStats, cpu float64, rss int) error {
	query := `INSERT INTO falcon_stats (timestamp, auth_exec_count, kills, files_scanned, pr2_events_1m, cpu_usage, memory_rss, es_drops, network_connections) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := d.db.Exec(query, time.Now(), stats.AuthExecCount, stats.Kills, stats.FilesScanned, stats.PR2Events1m, cpu, rss, stats.ESDrops, stats.NetworkConnections)
	return err
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// ReadRecentStats reads the most recent stats
func (d *Database) ReadRecentStats(limit int) ([]string, error) {
	query := `SELECT timestamp, auth_exec_count, kills, files_scanned, pr2_events_1m, cpu_usage, memory_rss, es_drops, network_connections FROM falcon_stats ORDER BY timestamp DESC LIMIT ?`
	rows, err := d.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var results []string
	for rows.Next() {
		var ts time.Time
		var auth, kills, files, pr2, memory, drops, net int
		var cpu float64
		if err := rows.Scan(&ts, &auth, &kills, &files, &pr2, &cpu, &memory, &drops, &net); err != nil {
			continue
		}
		results = append(results, fmt.Sprintf("[%s] CPU: %.1f%% | RAM: %dKB | Execs: %d (Drops: %d) | Scans: %d | Net: %d | Kills: %d", 
			ts.Format(time.RFC3339), cpu, memory, auth, drops, files, net, kills))
	}
	return results, nil
}

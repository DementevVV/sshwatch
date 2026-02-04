package db

import "database/sql"

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS servers (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL UNIQUE,
        ip_address TEXT NOT NULL,
        port INTEGER DEFAULT 22,
        username TEXT NOT NULL,
        password_encrypted TEXT NOT NULL,
        agent_installed BOOLEAN DEFAULT 0,
        agent_enabled BOOLEAN DEFAULT 0,
        last_check DATETIME,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`,
	`CREATE TABLE IF NOT EXISTS config (
        key TEXT PRIMARY KEY,
        value TEXT NOT NULL
    );`,
	`CREATE TABLE IF NOT EXISTS logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        server_id INTEGER,
        action TEXT,
        status TEXT,
        message TEXT,
        timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (server_id) REFERENCES servers(id)
    );`,
	`CREATE INDEX IF NOT EXISTS idx_logs_server_id ON logs(server_id);`,
}

func applyMigrations(d *sql.DB) error {
	for _, stmt := range migrations {
		if _, err := d.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

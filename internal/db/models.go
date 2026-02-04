package db

import (
	"database/sql"
	"time"
)

type Server struct {
	ID                int64
	Name              string
	IPAddress         string
	Port              int
	Username          string
	PasswordEncrypted string
	AgentInstalled    bool
	AgentEnabled      bool
	LastCheck         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type LogEntry struct {
	ID        int64
	ServerID  sql.NullInt64
	Action    sql.NullString
	Status    sql.NullString
	Message   sql.NullString
	Timestamp time.Time
}

func (d *DB) AddServer(s *Server) error {
	res, err := d.sql.Exec(
		`INSERT INTO servers (name, ip_address, port, username, password_encrypted, agent_installed, agent_enabled)
         VALUES (?, ?, ?, ?, ?, ?, ?);`,
		s.Name, s.IPAddress, s.Port, s.Username, s.PasswordEncrypted, s.AgentInstalled, s.AgentEnabled,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	s.ID = id
	return nil
}

func (d *DB) UpdateServer(s *Server) error {
	_, err := d.sql.Exec(
		`UPDATE servers
         SET name = ?, ip_address = ?, port = ?, username = ?, password_encrypted = ?, agent_installed = ?, agent_enabled = ?, last_check = ?, updated_at = CURRENT_TIMESTAMP
         WHERE id = ?;`,
		s.Name, s.IPAddress, s.Port, s.Username, s.PasswordEncrypted, s.AgentInstalled, s.AgentEnabled, s.LastCheck, s.ID,
	)
	return err
}

func (d *DB) DeleteServerByID(id int64) error {
	_, err := d.sql.Exec(`DELETE FROM servers WHERE id = ?;`, id)
	return err
}

func (d *DB) GetServerByName(name string) (*Server, error) {
	row := d.sql.QueryRow(
		`SELECT id, name, ip_address, port, username, password_encrypted, agent_installed, agent_enabled, last_check, created_at, updated_at
         FROM servers WHERE name = ?;`,
		name,
	)
	return scanServer(row)
}

func (d *DB) GetServerByID(id int64) (*Server, error) {
	row := d.sql.QueryRow(
		`SELECT id, name, ip_address, port, username, password_encrypted, agent_installed, agent_enabled, last_check, created_at, updated_at
         FROM servers WHERE id = ?;`,
		id,
	)
	return scanServer(row)
}

func (d *DB) ListServers() ([]Server, error) {
	rows, err := d.sql.Query(
		`SELECT id, name, ip_address, port, username, password_encrypted, agent_installed, agent_enabled, last_check, created_at, updated_at
         FROM servers ORDER BY name;`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	servers := make([]Server, 0)
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		servers = append(servers, *s)
	}
	return servers, rows.Err()
}

func scanServer(scanner interface{ Scan(dest ...any) error }) (*Server, error) {
	var s Server
	var lastCheck sql.NullTime
	if err := scanner.Scan(
		&s.ID,
		&s.Name,
		&s.IPAddress,
		&s.Port,
		&s.Username,
		&s.PasswordEncrypted,
		&s.AgentInstalled,
		&s.AgentEnabled,
		&lastCheck,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if lastCheck.Valid {
		s.LastCheck = &lastCheck.Time
	}
	return &s, nil
}

func (d *DB) SetConfig(key, value string) error {
	_, err := d.sql.Exec(
		`INSERT INTO config (key, value) VALUES (?, ?)
         ON CONFLICT(key) DO UPDATE SET value = excluded.value;`,
		key, value,
	)
	return err
}

func (d *DB) GetConfig(key string) (string, bool, error) {
	var value string
	err := d.sql.QueryRow(`SELECT value FROM config WHERE key = ?;`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

// AddLog adds a log entry to the database
func (d *DB) AddLog(serverID int64, action, status, message string) error {
	_, err := d.sql.Exec(
		`INSERT INTO logs (server_id, action, status, message) VALUES (?, ?, ?, ?);`,
		serverID, action, status, message,
	)
	return err
}

// GetLogsByServerID retrieves logs for a specific server
func (d *DB) GetLogsByServerID(serverID int64, limit int) ([]LogEntry, error) {
	rows, err := d.sql.Query(
		`SELECT id, server_id, action, status, message, timestamp 
		 FROM logs WHERE server_id = ? ORDER BY timestamp DESC LIMIT ?;`,
		serverID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	logs := make([]LogEntry, 0)
	for rows.Next() {
		var l LogEntry
		if err := rows.Scan(&l.ID, &l.ServerID, &l.Action, &l.Status, &l.Message, &l.Timestamp); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

// GetRecentLogs retrieves recent logs across all servers
func (d *DB) GetRecentLogs(limit int) ([]LogEntry, error) {
	rows, err := d.sql.Query(
		`SELECT id, server_id, action, status, message, timestamp 
		 FROM logs ORDER BY timestamp DESC LIMIT ?;`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	logs := make([]LogEntry, 0)
	for rows.Next() {
		var l LogEntry
		if err := rows.Scan(&l.ID, &l.ServerID, &l.Action, &l.Status, &l.Message, &l.Timestamp); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

package db

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
	mu   sync.RWMutex
}

type Agent struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        int64     `json:"id"`
	AgentID   int64     `json:"agent_id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID        int64     `json:"id"`
	SessionID int64     `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Tokens    int       `json:"tokens"`
	CreatedAt time.Time `json:"created_at"`
}

type Goal struct {
	ID          int64     `json:"id"`
	SessionID   int64     `json:"session_id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func Init(ctx context.Context, dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	conn.SetMaxOpenConns(1)
	conn.SetConnMaxLifetime(time.Hour)

	db := &DB{conn: conn}
	if err := db.migrate(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func (d *DB) migrate(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS agents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		model TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		agent_id INTEGER REFERENCES agents(id),
		name TEXT DEFAULT '',
		status TEXT DEFAULT 'active',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id INTEGER REFERENCES sessions(id),
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		tokens INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS goals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id INTEGER REFERENCES sessions(id),
		description TEXT NOT NULL,
		status TEXT DEFAULT 'running',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS configs (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id);
	CREATE INDEX IF NOT EXISTS idx_goals_session ON goals(session_id);
	`
	_, err := d.conn.ExecContext(ctx, schema)
	return err
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) CreateAgent(ctx context.Context, name, model string) (*Agent, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	res, err := d.conn.ExecContext(ctx,
		"INSERT INTO agents (name, model) VALUES (?, ?)", name, model)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Agent{ID: id, Name: name, Model: model, CreatedAt: time.Now()}, nil
}

func (d *DB) GetAgent(ctx context.Context, name string) (*Agent, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	row := d.conn.QueryRowContext(ctx,
		"SELECT id, name, model, created_at FROM agents WHERE name = ?", name)
	var a Agent
	err := row.Scan(&a.ID, &a.Name, &a.Model, &a.CreatedAt)
	return &a, err
}

func (d *DB) CreateSession(ctx context.Context, agentID int64, name string) (*Session, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	res, err := d.conn.ExecContext(ctx,
		"INSERT INTO sessions (agent_id, name) VALUES (?, ?)", agentID, name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Session{ID: id, AgentID: agentID, Name: name, Status: "active", CreatedAt: time.Now()}, nil
}

func (d *DB) AddMessage(ctx context.Context, sessionID int64, role, content string, tokens int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.conn.ExecContext(ctx,
		"INSERT INTO messages (session_id, role, content, tokens) VALUES (?, ?, ?, ?)",
		sessionID, role, content, tokens)
	if err == nil {
		d.conn.ExecContext(ctx,
			"UPDATE sessions SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", sessionID)
	}
	return err
}

func (d *DB) GetMessages(ctx context.Context, sessionID int64, limit int) ([]Message, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	rows, err := d.conn.QueryContext(ctx,
		"SELECT id, session_id, role, content, tokens, created_at FROM messages WHERE session_id = ? ORDER BY id DESC LIMIT ?",
		sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.Tokens, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}

func (d *DB) CreateGoal(ctx context.Context, sessionID int64, desc string) (*Goal, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	res, err := d.conn.ExecContext(ctx,
		"INSERT INTO goals (session_id, description) VALUES (?, ?)", sessionID, desc)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Goal{ID: id, SessionID: sessionID, Description: desc, Status: "running"}, nil
}

func (d *DB) GetActiveGoal(ctx context.Context, sessionID int64) (*Goal, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	row := d.conn.QueryRowContext(ctx,
		"SELECT id, session_id, description, status, created_at FROM goals WHERE session_id = ? AND status = 'running' ORDER BY id DESC LIMIT 1",
		sessionID)
	var g Goal
	err := row.Scan(&g.ID, &g.SessionID, &g.Description, &g.Status, &g.CreatedAt)
	return &g, err
}

func (d *DB) UpdateGoalStatus(ctx context.Context, goalID int64, status string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.conn.ExecContext(ctx,
		"UPDATE goals SET status = ? WHERE id = ?", status, goalID)
	return err
}

func (d *DB) GetConfig(ctx context.Context, key string) (string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	row := d.conn.QueryRowContext(ctx, "SELECT value FROM configs WHERE key = ?", key)
	var val string
	err := row.Scan(&val)
	return val, err
}

func (d *DB) SetConfig(ctx context.Context, key, value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.conn.ExecContext(ctx,
		"INSERT OR REPLACE INTO configs (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)",
		key, value)
	return err
}

func (d *DB) AgentCount(ctx context.Context) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	row := d.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM agents")
	var n int
	err := row.Scan(&n)
	return n, err
}

func (d *DB) SessionCount(ctx context.Context) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	row := d.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM sessions")
	var n int
	err := row.Scan(&n)
	return n, err
}
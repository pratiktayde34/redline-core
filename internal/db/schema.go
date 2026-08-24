package db

import "database/sql"

func runMigrations(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS system_config (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		session_token TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		source_type TEXT NOT NULL CHECK (source_type IN ('GIT', 'ARCHIVE_UPLOAD')),
		git_repo_url TEXT,
		git_branch TEXT DEFAULT 'main',
		build_type TEXT NOT NULL CHECK (build_type IN ('NIXPACKS', 'DOCKERFILE', 'COMPOSE')),
		exposure_mode TEXT NOT NULL CHECK (exposure_mode IN ('LOCAL_PORT', 'WEB_URL')),
		assigned_host_port INTEGER UNIQUE CHECK (assigned_host_port BETWEEN 1024 AND 65535),
		custom_domain TEXT UNIQUE,
		container_target_port INTEGER DEFAULT 3000,
		active_container_id TEXT,
		cpu_limit_cores REAL DEFAULT 1.0,
		memory_limit_mb INTEGER DEFAULT 512,
		auto_deploy BOOLEAN DEFAULT FALSE,
		webhook_secret TEXT,
		status TEXT NOT NULL CHECK (status IN ('IDLE', 'BUILDING', 'RUNNING', 'FAILED', 'STOPPED')),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status);
	CREATE INDEX IF NOT EXISTS idx_projects_exposure ON projects(exposure_mode);

	CREATE TABLE IF NOT EXISTS project_env_vars (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		key TEXT NOT NULL,
		value_encrypted TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(project_id, key)
	);

	CREATE TABLE IF NOT EXISTS project_volumes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		volume_name TEXT NOT NULL,                         -- Slug name (e.g., 'data', 'uploads')
		host_path TEXT NOT NULL,                           -- Physical path
		container_mount_path TEXT NOT NULL,                -- Target mount path
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(project_id, volume_name),
		UNIQUE(project_id, container_mount_path)
	);

	CREATE TABLE IF NOT EXISTS deployments (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
		build_type TEXT NOT NULL,
		commit_hash TEXT,
		commit_message TEXT,
		image_tag TEXT,
		container_ids TEXT,                                -- JSON Array of string container IDs
		status TEXT NOT NULL CHECK (status IN ('QUEUED', 'BUILDING', 'DEPLOYING', 'SUCCESS', 'FAILED', 'CANCELLED')),
		build_logs TEXT,
		exit_code INTEGER,
		duration_ms INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		completed_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_deployments_project ON deployments(project_id);
	CREATE INDEX IF NOT EXISTS idx_deployments_created ON deployments(created_at DESC);
	`
	_, err := db.Exec(query)
	return err
}

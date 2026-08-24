package db

import "time"

type SystemConfig struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	SessionToken *string   `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	SourceType          string    `json:"source_type"`
	GitRepoURL          *string   `json:"git_repo_url"`
	GitBranch           string    `json:"git_branch"`
	BuildType           string    `json:"build_type"`
	ExposureMode        string    `json:"exposure_mode"`
	AssignedHostPort    *int      `json:"assigned_host_port"`
	CustomDomain        *string   `json:"custom_domain"`
	ContainerTargetPort int       `json:"container_target_port"`
	ActiveContainerID   *string   `json:"active_container_id"`
	CPULimitCores       float64   `json:"cpu_limit_cores"`
	MemoryLimitMB       int       `json:"memory_limit_mb"`
	AutoDeploy          bool      `json:"auto_deploy"`
	WebhookSecret       *string   `json:"webhook_secret"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ProjectEnvVar struct {
	ID             int       `json:"id"`
	ProjectID      string    `json:"project_id"`
	Key            string    `json:"key"`
	ValueEncrypted string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}

type ProjectVolume struct {
	ID                 int       `json:"id"`
	ProjectID          string    `json:"project_id"`
	VolumeName         string    `json:"volume_name"`
	HostPath           string    `json:"host_path"`
	ContainerMountPath string    `json:"container_mount_path"`
	CreatedAt          time.Time `json:"created_at"`
}

type Deployment struct {
	ID            string     `json:"id"`
	ProjectID     string     `json:"project_id"`
	BuildType     string     `json:"build_type"`
	CommitHash    *string    `json:"commit_hash"`
	CommitMessage *string    `json:"commit_message"`
	ImageTag      *string    `json:"image_tag"`
	ContainerIDs  *string    `json:"container_ids"`
	Status        string     `json:"status"`
	BuildLogs     *string    `json:"build_logs"`
	ExitCode      *int       `json:"exit_code"`
	DurationMs    *int       `json:"duration_ms"`
	CreatedAt     time.Time  `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at"`
}

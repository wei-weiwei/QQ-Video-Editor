package model

import "time"

type BindSession struct {
	QQID      string    `json:"qq_id"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type User struct {
	QQID          string    `json:"qq_id"`
	BoundAt       time.Time `json:"bound_at"`
	NoticeSent    bool      `json:"notice_sent"`
	LastActiveAt  time.Time `json:"last_active_at"`
	PlatformUsers []string  `json:"platform_users"`
}

type Material struct {
	ID          string    `json:"id"`
	QQID        string    `json:"qq_id"`
	FileName    string    `json:"file_name"`
	SizeMB      int64     `json:"size_mb"`
	StorageType string    `json:"storage_type"`
	UploadID    string    `json:"upload_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskStatus string

const (
	TaskQueued     TaskStatus = "queued"
	TaskRunning    TaskStatus = "running"
	TaskCompleted  TaskStatus = "completed"
	TaskFailed     TaskStatus = "failed"
	DeliveryDirect string     = "direct_file"
	DeliveryLink   string     = "download_link"
)

type Task struct {
	ID           string     `json:"id"`
	QQID         string     `json:"qq_id"`
	MaterialID   string     `json:"material_id"`
	Instruction  string     `json:"instruction"`
	Status       TaskStatus `json:"status"`
	OutputSizeMB int64      `json:"output_size_mb"`
	DeliveryMode string     `json:"delivery_mode"`
	DownloadURL  string     `json:"download_url"`
	ExtractCode  string     `json:"extract_code"`
	ErrMsg       string     `json:"err_msg"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

package config

import "time"

type Config struct {
	HTTPAddr      string
	MaxQQFileMB   int64
	RetentionDays int
	ChunkSizeMB   int64
	BaseDownload  string
}

func Default() Config {
	return Config{
		HTTPAddr:      ":8080",
		MaxQQFileMB:   200,
		RetentionDays: 7,
		ChunkSizeMB:   50,
		BaseDownload:  "https://oss.example.com/download",
	}
}

func (c Config) RetentionDuration() time.Duration {
	return time.Duration(c.RetentionDays) * 24 * time.Hour
}

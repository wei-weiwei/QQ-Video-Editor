package service

import (
	"fmt"
	"time"

	"qq-video-editor/internal/config"
	"qq-video-editor/internal/model"
	"qq-video-editor/internal/store"
)

type MaterialService struct {
	cfg   config.Config
	store *store.MemoryStore
}

func NewMaterialService(cfg config.Config, store *store.MemoryStore) *MaterialService {
	return &MaterialService{cfg: cfg, store: store}
}

type IntakeResult struct {
	Material          model.Material `json:"material"`
	RequiresMultipart bool           `json:"requires_multipart"`
	ChunkSizeMB       int64          `json:"chunk_size_mb,omitempty"`
	ChunkCount        int64          `json:"chunk_count,omitempty"`
	UploadGuide       string         `json:"upload_guide,omitempty"`
}

func (s *MaterialService) Intake(qqID, fileName string, sizeMB int64) IntakeResult {
	id := fmt.Sprintf("mat_%d", time.Now().UnixNano())
	m := model.Material{
		ID:        id,
		QQID:      qqID,
		FileName:  fileName,
		SizeMB:    sizeMB,
		CreatedAt: time.Now(),
	}
	if sizeMB <= s.cfg.MaxQQFileMB {
		m.StorageType = "qq_direct"
		s.store.SaveMaterial(m)
		return IntakeResult{Material: m}
	}

	m.StorageType = "oss_multipart"
	m.UploadID = fmt.Sprintf("upload_%d", time.Now().UnixNano())
	s.store.SaveMaterial(m)
	count := (sizeMB + s.cfg.ChunkSizeMB - 1) / s.cfg.ChunkSizeMB
	return IntakeResult{
		Material:          m,
		RequiresMultipart: true,
		ChunkSizeMB:       s.cfg.ChunkSizeMB,
		ChunkCount:        count,
		UploadGuide:       "文件超过 200MB，请使用分片上传链接上传，支持断点续传。",
	}
}

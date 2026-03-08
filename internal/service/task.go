package service

import (
	"fmt"
	"math/rand"
	"time"

	"qq-video-editor/internal/config"
	"qq-video-editor/internal/model"
	"qq-video-editor/internal/store"
)

type TaskService struct {
	cfg   config.Config
	store *store.MemoryStore
	queue chan string
}

func NewTaskService(cfg config.Config, store *store.MemoryStore) *TaskService {
	s := &TaskService{cfg: cfg, store: store, queue: make(chan string, 1024)}
	go s.worker()
	return s
}

func (s *TaskService) Create(qqID, materialID, instruction string) (model.Task, error) {
	m, ok := s.store.GetMaterial(materialID)
	if !ok {
		return model.Task{}, fmt.Errorf("material not found")
	}
	t := model.Task{
		ID:          fmt.Sprintf("task_%d", time.Now().UnixNano()),
		QQID:        qqID,
		MaterialID:  materialID,
		Instruction: instruction,
		Status:      model.TaskQueued,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	s.store.SaveTask(t)
	_ = m
	s.queue <- t.ID
	return t, nil
}

func (s *TaskService) Get(id string) (model.Task, bool) {
	return s.store.GetTask(id)
}

func (s *TaskService) worker() {
	for id := range s.queue {
		t, ok := s.store.GetTask(id)
		if !ok {
			continue
		}
		t.Status = model.TaskRunning
		t.UpdatedAt = time.Now()
		s.store.SaveTask(t)

		time.Sleep(500 * time.Millisecond)
		m, ok := s.store.GetMaterial(t.MaterialID)
		if !ok {
			t.Status = model.TaskFailed
			t.ErrMsg = "素材不存在"
			t.UpdatedAt = time.Now()
			s.store.SaveTask(t)
			continue
		}

		output := max(1, m.SizeMB+int64(rand.Intn(30))-10)
		t.OutputSizeMB = output
		t.Status = model.TaskCompleted
		t.UpdatedAt = time.Now()
		if output <= s.cfg.MaxQQFileMB {
			t.DeliveryMode = model.DeliveryDirect
		} else {
			t.DeliveryMode = model.DeliveryLink
			t.DownloadURL = fmt.Sprintf("%s/%s", s.cfg.BaseDownload, t.ID)
			t.ExtractCode = fmt.Sprintf("%06d", rand.Intn(1000000))
		}
		s.store.SaveTask(t)
	}
}

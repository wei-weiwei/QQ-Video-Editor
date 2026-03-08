package service

import (
	"time"

	"qq-video-editor/internal/config"
	"qq-video-editor/internal/store"
)

func StartCleanupLoop(cfg config.Config, st *store.MemoryStore) {
	ticker := time.NewTicker(1 * time.Hour)
	go func() {
		for range ticker.C {
			st.DeleteExpired(cfg.RetentionDuration())
		}
	}()
}

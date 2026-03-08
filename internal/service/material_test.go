package service

import (
	"testing"

	"qq-video-editor/internal/config"
	"qq-video-editor/internal/store"
)

func TestIntakeSplitBySize(t *testing.T) {
	st := store.NewMemoryStore()
	svc := NewMaterialService(config.Default(), st)

	small := svc.Intake("10001", "a.mp4", 120)
	if small.RequiresMultipart {
		t.Fatal("small file should not require multipart")
	}

	big := svc.Intake("10001", "b.mp4", 450)
	if !big.RequiresMultipart || big.ChunkCount == 0 {
		t.Fatal("big file should require multipart with chunks")
	}
}

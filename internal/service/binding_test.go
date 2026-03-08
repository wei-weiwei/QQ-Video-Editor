package service

import (
	"testing"

	"qq-video-editor/internal/store"
)

func TestBindingFlow(t *testing.T) {
	st := store.NewMemoryStore()
	svc := NewBindingService(st)
	code := svc.RequestCode("123")
	if code == "" {
		t.Fatal("code should not be empty")
	}
	if svc.VerifyCode("123", "000000") {
		t.Fatal("wrong code should fail")
	}
	if !svc.VerifyCode("123", code) {
		t.Fatal("correct code should pass")
	}
	if !svc.IsBound("123") {
		t.Fatal("user should be bound")
	}
}

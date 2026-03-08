package service

import (
	"fmt"
	"math/rand"
	"time"

	"qq-video-editor/internal/model"
	"qq-video-editor/internal/store"
)

type BindingService struct {
	store *store.MemoryStore
}

func NewBindingService(store *store.MemoryStore) *BindingService {
	return &BindingService{store: store}
}

func (s *BindingService) RequestCode(qqID string) string {
	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	s.store.SaveBindSession(model.BindSession{
		QQID:      qqID,
		Code:      code,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	})
	return code
}

func (s *BindingService) VerifyCode(qqID, code string) bool {
	session, ok := s.store.GetBindSession(qqID)
	if !ok || time.Now().After(session.ExpiresAt) || session.Code != code {
		return false
	}
	s.store.DeleteBindSession(qqID)

	u, ok := s.store.GetUser(qqID)
	if !ok {
		u = model.User{QQID: qqID, BoundAt: time.Now()}
	}
	u.BoundAt = time.Now()
	u.LastActiveAt = time.Now()
	s.store.UpsertUser(u)
	return true
}

func (s *BindingService) IsBound(qqID string) bool {
	u, ok := s.store.GetUser(qqID)
	return ok && !u.BoundAt.IsZero()
}

func (s *BindingService) TouchAndNeedNotice(qqID string) bool {
	u, ok := s.store.GetUser(qqID)
	if !ok {
		u = model.User{QQID: qqID}
	}
	need := !u.NoticeSent
	u.NoticeSent = true
	u.LastActiveAt = time.Now()
	s.store.UpsertUser(u)
	return need
}

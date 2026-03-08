package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"qq-video-editor/internal/service"
)

type Server struct {
	bindSvc     *service.BindingService
	materialSvc *service.MaterialService
	taskSvc     *service.TaskService
	mux         *http.ServeMux
}

func NewServer(bind *service.BindingService, mat *service.MaterialService, task *service.TaskService) *Server {
	s := &Server{bindSvc: bind, materialSvc: mat, taskSvc: task, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("/health", s.health)
	s.mux.HandleFunc("/auth/bind/request", s.bindRequest)
	s.mux.HandleFunc("/auth/bind/verify", s.bindVerify)
	s.mux.HandleFunc("/materials/intake", s.intake)
	s.mux.HandleFunc("/tasks", s.createTask)
	s.mux.HandleFunc("/tasks/", s.getTask)
	s.mux.HandleFunc("/qq/message", s.qqMessage)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func methodGuard(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return false
	}
	return true
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type bindReq struct {
	QQID string `json:"qq_id"`
}
type verifyReq struct {
	QQID string `json:"qq_id"`
	Code string `json:"code"`
}
type intakeReq struct {
	QQID     string `json:"qq_id"`
	FileName string `json:"file_name"`
	SizeMB   int64  `json:"size_mb"`
}
type taskReq struct {
	QQID        string `json:"qq_id"`
	MaterialID  string `json:"material_id"`
	Instruction string `json:"instruction"`
}
type qqMsgReq struct {
	QQID     string `json:"qq_id"`
	ChatType string `json:"chat_type"`
	AtBot    bool   `json:"at_bot"`
	Text     string `json:"text"`
}

func (s *Server) bindRequest(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req bindReq
	if err := decode(r, &req); err != nil || req.QQID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	code := s.bindSvc.RequestCode(req.QQID)
	writeJSON(w, http.StatusOK, map[string]string{"message": "验证码已发送", "code": code})
}

func (s *Server) bindVerify(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req verifyReq
	if err := decode(r, &req); err != nil || req.QQID == "" || req.Code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if !s.bindSvc.VerifyCode(req.QQID, req.Code) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "验证码错误或过期"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "绑定成功"})
}

func (s *Server) intake(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req intakeReq
	if err := decode(r, &req); err != nil || req.QQID == "" || req.FileName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if !s.bindSvc.IsBound(req.QQID) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "请先绑定账号"})
		return
	}
	writeJSON(w, http.StatusOK, s.materialSvc.Intake(req.QQID, req.FileName, req.SizeMB))
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req taskReq
	if err := decode(r, &req); err != nil || req.QQID == "" || req.MaterialID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if !s.bindSvc.IsBound(req.QQID) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "请先绑定账号"})
		return
	}
	t, err := s.taskSvc.Create(req.QQID, req.MaterialID, req.Instruction)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "task id required"})
		return
	}
	t, ok := s.taskSvc.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "任务不存在"})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) qqMessage(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req qqMsgReq
	if err := decode(r, &req); err != nil || req.QQID == "" || req.ChatType == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.ChatType == "group" && !req.AtBot {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": true, "reason": "群聊仅响应@机器人指令"})
		return
	}
	notice := ""
	if s.bindSvc.TouchAndNeedNotice(req.QQID) {
		notice = "本机器人仅提供非商用视频剪辑服务，请勿上传侵权/违法素材，素材存储周期为7天。"
	}
	if req.Text == "绑定账号" {
		code := s.bindSvc.RequestCode(req.QQID)
		writeJSON(w, http.StatusOK, map[string]any{"message": "请回填验证码完成绑定", "code": code, "notice": notice})
		return
	}
	if !s.bindSvc.IsBound(req.QQID) {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "请先发送“绑定账号”完成绑定", "notice": notice})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "指令已接收", "notice": notice})
}

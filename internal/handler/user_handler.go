package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"practice5/internal/domain"
	"practice5/internal/repository"
)

type UserRepository interface {
	GetPaginatedUsers(filter domain.UserFilter, params domain.PaginationParams) (domain.PaginatedResponse, error)
	GetCursorPaginatedUsers(filter domain.UserFilter, params domain.CursorParams) (domain.CursorPaginatedResponse, error)
	GetCommonFriends(userID1, userID2 int) ([]domain.User, error)
	AddFriendship(userID, friendID int) error
	SoftDeleteUser(userID int) error
	GetFriendRecommendations(userID int) ([]domain.User, error)
}

type UserHandler struct {
	repo UserRepository
}

func New(repo UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	filter, err := parseUserFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	params, err := parsePaginationParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.repo.GetPaginatedUsers(filter, params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) GetUsersCursor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	filter, err := parseUserFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	params, err := parseCursorParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.repo.GetCursorPaginatedUsers(filter, params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) GetCommonFriends(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID1, err := parseRequiredIntQuery(r, "user_id1")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	userID2, err := parseRequiredIntQuery(r, "user_id2")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	users, err := h.repo.GetCommonFriends(userID1, userID2)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) PostFriendship(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		UserID   int `json:"user_id"`
		FriendID int `json:"friend_id"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if err := h.repo.AddFriendship(req.UserID, req.FriendID); err != nil {
		switch {
		case errors.Is(err, repository.ErrFriendshipExists), errors.Is(err, repository.ErrInvalidFriendship):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"status": "friendship created"})
}

func (h *UserHandler) UsersByIDRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/users/"), "/")
	if path == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) == 1 {
		h.handleDeleteUser(w, r, parts[0])
		return
	}

	if len(parts) == 2 && parts[1] == "recommendations" {
		h.handleRecommendations(w, r, parts[0])
		return
	}

	writeError(w, http.StatusNotFound, "not found")
}

func (h *UserHandler) handleDeleteUser(w http.ResponseWriter, r *http.Request, rawID string) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id, err := strconv.Atoi(rawID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return
	}

	if err := h.repo.SoftDeleteUser(id); err != nil {
		if errors.Is(err, repository.ErrUserNotFoundOrDeleted) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "user deleted"})
}

func (h *UserHandler) handleRecommendations(w http.ResponseWriter, r *http.Request, rawID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id, err := strconv.Atoi(rawID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return
	}

	users, err := h.repo.GetFriendRecommendations(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func parseUserFilter(r *http.Request) (domain.UserFilter, error) {
	q := r.URL.Query()
	filter := domain.UserFilter{}

	if raw := strings.TrimSpace(q.Get("id")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return domain.UserFilter{}, errors.New("id must be an integer")
		}
		filter.ID = &v
	}

	if raw := strings.TrimSpace(q.Get("name")); raw != "" {
		filter.Name = &raw
	}

	if raw := strings.TrimSpace(q.Get("email")); raw != "" {
		filter.Email = &raw
	}

	if raw := strings.TrimSpace(q.Get("gender")); raw != "" {
		filter.Gender = &raw
	}

	if raw := strings.TrimSpace(q.Get("birth_date")); raw != "" {
		v, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return domain.UserFilter{}, errors.New("birth_date must be in format YYYY-MM-DD")
		}
		filter.BirthDate = &v
	}

	if raw := strings.TrimSpace(q.Get("status")); raw != "" {
		status := strings.ToLower(raw)
		if status != "active" && status != "deleted" {
			return domain.UserFilter{}, errors.New("status must be either active or deleted")
		}
		filter.Status = &status
	}

	return filter, nil
}

func parsePaginationParams(r *http.Request) (domain.PaginationParams, error) {
	q := r.URL.Query()

	page := 1
	if raw := strings.TrimSpace(q.Get("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return domain.PaginationParams{}, errors.New("page must be a positive integer")
		}
		page = v
	}

	pageSize := 10
	if raw := strings.TrimSpace(q.Get("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return domain.PaginationParams{}, errors.New("page_size must be a positive integer")
		}
		pageSize = v
	}

	return domain.PaginationParams{
		Page:     page,
		PageSize: pageSize,
		OrderBy:  q.Get("order_by"),
	}, nil
}

func parseCursorParams(r *http.Request) (domain.CursorParams, error) {
	q := r.URL.Query()

	pageSize := 10
	if raw := strings.TrimSpace(q.Get("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return domain.CursorParams{}, errors.New("page_size must be a positive integer")
		}
		pageSize = v
	}

	var cursor *int
	if raw := strings.TrimSpace(q.Get("cursor")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return domain.CursorParams{}, errors.New("cursor must be an integer")
		}
		cursor = &v
	}

	return domain.CursorParams{Cursor: cursor, PageSize: pageSize}, nil
}

func parseRequiredIntQuery(r *http.Request, key string) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, fmt.Errorf("%s is required", key)
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}

	return v, nil
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

package handlers

import (
	"blogging-platform-api/models"
	"blogging-platform-api/repository"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type PostHandler struct {
	repo repository.PostRepository
}

func NewPostHandler(repo repository.PostRepository) *PostHandler {
	return &PostHandler{repo: repo}
}

func (h *PostHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	path := strings.TrimPrefix(r.URL.Path, "/posts")
	path = strings.TrimPrefix(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.getAllPosts(w, r)
		case http.MethodPost:
			h.createPost(w, r)
		default:
			h.methodNotAllowed(w)
		}
	} else {
		id, err := strconv.Atoi(path)
		if err != nil {
			h.badRequest(w, "invalid post ID")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.getPost(w, r, id)
		case http.MethodPut:
			h.updatePost(w, r, id)
		case http.MethodDelete:
			h.deletePost(w, r, id)
		default:
			h.methodNotAllowed(w)
		}
	}
}

func (h *PostHandler) createPost(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.badRequest(w, "invalid JSON: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		h.badRequest(w, err.Error())
		return
	}

	post := req.ToPost()
	created, err := h.repo.Create(post)
	if err != nil {
		h.internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *PostHandler) getAllPosts(w http.ResponseWriter, r *http.Request) {
	searchTerm := r.URL.Query().Get("term")

	posts, err := h.repo.GetAll(searchTerm)
	if err != nil {
		h.internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) getPost(w http.ResponseWriter, r *http.Request, id int) {
	post, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			h.notFound(w)
			return
		}
		h.internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) updatePost(w http.ResponseWriter, r *http.Request, id int) {
	var req models.UpdatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.badRequest(w, "invalid JSON: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		h.badRequest(w, err.Error())
		return
	}

	post := &models.Post{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Tags:     req.Tags,
	}

	updated, err := h.repo.Update(id, post)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			h.notFound(w)
			return
		}
		h.internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updated)
}

func (h *PostHandler) deletePost(w http.ResponseWriter, r *http.Request, id int) {
	err := h.repo.Delete(id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			h.notFound(w)
			return
		}
		h.internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *PostHandler) badRequest(w http.ResponseWriter, message string) {
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func (h *PostHandler) notFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(ErrorResponse{Error: "post not found"})
}

func (h *PostHandler) methodNotAllowed(w http.ResponseWriter) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed"})
}

func (h *PostHandler) internalError(w http.ResponseWriter, err error) {
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(ErrorResponse{Error: "internal server error"})
}

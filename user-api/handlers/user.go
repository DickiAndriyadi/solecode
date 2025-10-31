package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"user-api/models"
	"user-api/repositories"
	"user-api/utils"
)

type UserHandler struct {
	repo repositories.UserRepositories
}

func NewUserHandler(repo repositories.UserRepositories) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "Invalid JSON",
		})
		return
	}

	if err := utils.ValidateUser(input.Name, input.Email); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	user := &models.User{
		ID:    uuid.New().String(),
		Name:  input.Name,
		Email: input.Email,
	}

	h.repo.Create(user)
	utils.SendResponse(w, utils.Response{
		Code:    http.StatusCreated,
		Message: "User created",
		Data:    user,
	})
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if strings.TrimSpace(id) == "" {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "Invalid user ID",
		})
		return
	}

	user, err := h.repo.Get(id)
	if err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		})
		return
	}

	utils.SendResponse(w, utils.Response{
		Code:    http.StatusOK,
		Message: "User found",
		Data:    user,
	})
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if strings.TrimSpace(id) == "" {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "Invalid user ID",
		})
		return
	}

	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	if err := utils.ValidateUser(input.Name, input.Email); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	user := &models.User{
		ID:    id,
		Name:  input.Name,
		Email: input.Email,
	}

	if err := h.repo.Update(user); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		})
		return
	}

	utils.SendResponse(w, utils.Response{
		Code:    http.StatusOK,
		Message: "User updated",
		Data:    user,
	})
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if strings.TrimSpace(id) == "" {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "Invalid user ID",
		})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		utils.SendResponse(w, utils.Response{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		})
		return
	}

	utils.SendResponse(w, utils.Response{
		Code:    http.StatusOK,
		Message: "User deleted",
	})
}

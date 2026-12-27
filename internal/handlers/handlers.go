package handlers

import (
	"response-tracker-service/internal/database"
	"response-tracker-service/internal/helper"
	"response-tracker-service/internal/models"
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	store *database.TaskStore
}

func NewHandlers(store *database.TaskStore) *Handler {
	return &Handler{store: store}
}

func respondWithJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func (h *Handler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Ошибка получения задач: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, err := helper.GetIdFromURL(r.URL.Path)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный запрос: "+err.Error())
		return
	}

	task, err := h.store.GetById(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Ошибка получения задачи: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input models.CreateTaskInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный запрос: "+err.Error())
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Загаловок задачи обязателен")
		return
	}

	task, err := h.store.Create(&input)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Ошибка записи задачи: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := helper.GetIdFromURL(r.URL.Path)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный запрос: "+err.Error())
		return
	}

	var input models.UpdateTaskInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный запрос: "+err.Error())
		return
	}

	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Загаловок задачи обязателен")
		return
	}

	task, err := h.store.Update(id, &input)
	if err != nil {
		if strings.Contains(err.Error(), "запись с id не найдена") {
			respondWithError(w, http.StatusNotFound, "Задача не найдена")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Ошибка обновления задачи: "+err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := helper.GetIdFromURL(r.URL.Path)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный запрос: "+err.Error())
		return
	}

	err = h.store.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "запись с id не найдена") {
			respondWithError(w, http.StatusNotFound, "Задача не найдена")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Ошибка удаления задачи: "+err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"result": "Задача удалена"})
}

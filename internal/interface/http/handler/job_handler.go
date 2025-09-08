package handler

import (
	"background-job-service/internal/application/command"
	"background-job-service/internal/application/query"
	"background-job-service/internal/application/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type JobHandler struct {
	jobService *service.JobApplicationService
}

func NewJobHandler(jobService *service.JobApplicationService) *JobHandler {
	return &JobHandler{
		jobService: jobService,
	}
}

func (h *JobHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(uuid.UUID)

	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	// Parse query parameters
	q := query.ListJobsQuery{
		RequestBy: userID,
		Limit:     10, // default
		Offset:    0,  // default
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			q.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			q.Offset = offset
		}
	}

	if creatorIDStr := r.URL.Query().Get("creator_id"); creatorIDStr != "" {
		if creatorID, err := uuid.Parse(creatorIDStr); err == nil {
			q.CreatorID = &creatorID
		}
	}

	if status := r.URL.Query().Get("status"); status != "" {
		q.Status = &status
	}

	result, err := h.jobService.ListJobs(r.Context(), q)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to list jobs", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, result)
}

func (h *JobHandler) RegisterJob(w http.ResponseWriter, r *http.Request) {
	var cmd command.RegisterJobCommand

	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	userID, ok := r.Context().Value("user_id").(uuid.UUID)

	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	cmd.CreatorID = userID
	if err := h.validateRegisterJobCommand(cmd); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Validation failed", err)
		return
	}

	result, err := h.jobService.RegisterJob(r.Context(), cmd)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to register job", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusCreated, result)

}

func (h *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID", err)
		return
	}

	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	q := query.GetJobQuery{
		JobID:     jobID,
		RequestBy: userID,
	}

	result, err := h.jobService.GetJob(r.Context(), q)
	if err != nil {
		h.writeErrorResponse(w, http.StatusNotFound, "Job not found", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, result)
}

func (h *JobHandler) UpdateJob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID" , err)
		return
	}

	var cmd command.UpdateJobCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		h.writeErrorResponse(w , http.StatusBadRequest, "Invalid request body", err)
		return 
	}

	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return 
	}

	cmd.JobID = jobID
	cmd.UpdaterID = userID

	if err := h.jobService.UpdateJob(r.Context(), cmd); err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to update job", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, map[string]string{"message":"Job updated successfully"})

}

func (h *JobHandler) DeleteJob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID", err)
		return 
	}

	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	if err := h.jobService.DeleteJob(r.Context(), jobID, userID); err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete job", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, map[string]string{"message":"Job deleted successfully"})
}

// helper for handlers

func (h *JobHandler) writeSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *JobHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": false,
		"message": message,
	}

	if err != nil {
		response["error"] = err.Error()
	}

	json.NewEncoder(w).Encode(response)
}

func (h *JobHandler) validateRegisterJobCommand(cmd command.RegisterJobCommand) error {
	if cmd.Name == "" {
		return fmt.Errorf("job name is required")
	}
	if cmd.Schedule == "" {
		return fmt.Errorf("schedule is required")
	}
	if cmd.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if cmd.SourceType != "HTTP" && cmd.SourceType != "GRPC" && cmd.SourceType != "INTERNAL" {
		return fmt.Errorf("invalid source type")
	}
	return nil
}

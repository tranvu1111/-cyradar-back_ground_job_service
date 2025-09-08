package handler

import (
	"background-job-service/internal/application/query"
	"background-job-service/internal/application/service"
	"encoding/json"
	"net/http"
	"strconv"
	

	// "strconv"
	// "time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ExecutionHandler struct {
	executorService *service.JobExecutorService
}

func NewExecutionHandler(executorService *service.JobExecutorService) *ExecutionHandler {
	return &ExecutionHandler{
		executorService: executorService,
	}
}

func (h *ExecutionHandler) ExecuteJob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID", err)
		return
	}

	// Check user permissions (should be admin or job creator)
	_, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}   

	// Execute job
	if err := h.executorService.ExecuteJob(r.Context(), jobID); err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to execute job", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, map[string]string{
		"message": "Job execution started",
		"job_id":  jobID.String(),
	})
}


// GetExecutionHistory handles GET /jobs/{id}/executions
func (h *ExecutionHandler) GetExecutionHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID", err)
		return
	}

	// Get user ID from context
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	// Parse query parameters
	q := query.GetExecutionHistoryQuery{
		JobID:     jobID,
		RequestBy: userID,
		Limit:     20, // default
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

	if status := r.URL.Query().Get("status"); status != "" {
		q.Status = &status
	}

	result, err := h.executorService.GetExecutionHistory(r.Context(), q)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get execution history", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, result)
}

func (h *ExecutionHandler) GetExecutionStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid job ID", err)
		return
	}

	// Get user ID from context
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	q := query.GetExecutionStats{
		JobID:     jobID,
		RequestBy: userID,
		Days:     20, // default
		
	}

	if daysStr := r.URL.Query().Get("days"); daysStr != "" {
		if days, err := strconv.Atoi(daysStr); err == nil && days > 0 && days <= 100 {
			q.Days = days
		}
	}

	result, err := h.executorService.GetExecutionStats(r.Context(), q)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get execution history", err)
		return
	}

	h.writeSuccessResponse(w, http.StatusOK, result)

}

func (h *ExecutionHandler) writeSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}
	
	json.NewEncoder(w).Encode(response)
}

func (h *ExecutionHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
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
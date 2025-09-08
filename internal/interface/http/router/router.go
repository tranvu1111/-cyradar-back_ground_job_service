// internal/interface/http/router/router.go
package router

import (
	"net/http"
	"background-job-service/internal/interface/http/handler"
	"background-job-service/internal/interface/http/middleware"
	"github.com/gorilla/mux"
)

func NewRouter(
	jobHandler *handler.JobHandler,
	executionHandler *handler.ExecutionHandler,
	authMiddleware *middleware.AuthMiddleware,
	roleMiddleware *middleware.RoleCheckMiddleware,
) *mux.Router {
	r := mux.NewRouter()

	// Health check endpoint (no auth required)
	r.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	// API routes with authentication
	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(authMiddleware.Authenticate)

	// Job management routes
	jobs := api.PathPrefix("/jobs").Subrouter()
	
	// GET /jobs - List jobs (all authenticated users)
	jobs.HandleFunc("", jobHandler.ListJobs).Methods("GET")
	
	// POST /jobs - Create job (admin and user roles)
	jobs.Handle("", roleMiddleware.RequireRole("admin", "user")(http.HandlerFunc(jobHandler.RegisterJob))).Methods("POST")
	
	// GET /jobs/{id} - Get specific job
	jobs.HandleFunc("/{id}", jobHandler.GetJob).Methods("GET")
	
	// PUT /jobs/{id} - Update job (admin or creator)
	jobs.Handle("/{id}", roleMiddleware.RequireAdminOrCreator(http.HandlerFunc(jobHandler.UpdateJob))).Methods("PUT")
	
	// DELETE /jobs/{id} - Delete job (admin or creator)
	jobs.Handle("/{id}", roleMiddleware.RequireAdminOrCreator(http.HandlerFunc(jobHandler.DeleteJob))).Methods("DELETE")
	
	// POST /jobs/{id}/execute - Execute job manually (admin or creator)
	jobs.Handle("/{id}/execute", roleMiddleware.RequireAdminOrCreator(http.HandlerFunc(executionHandler.ExecuteJob))).Methods("POST")

	//GET /executions - List executions from a job id (execution history )
	jobs.HandleFunc("/{id}/executions",executionHandler.GetExecutionHistory).Methods("GET")

	// GET /jobs/{id}/stats - Get execution statistics
	jobs.HandleFunc("/{id}/stats", executionHandler.GetExecutionStats).Methods("GET")

	// executions := api.PathPrefix("/exec").Subrouter()
	// GET /executions - Get all executions (admin sees all, users see own)
	// executions.HandleFunc("", executionHandler.GetAllExecutions).Methods("GET")
	
	// GET /executions/running - Get currently running executions
	// executions.HandleFunc("/running", executionHandler.GetRunningExecutions).Methods("GET")
	
	// GET /executions/stats/system - Get system-wide execution statistics (admin only)
	// executions.Handle("/stats/system", roleMiddleware.RequireAdmin(http.HandlerFunc(executionHandler.GetSystemStats))).Methods("GET")
	

	// CORS middleware for all routes
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if req.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, req)
		})
	})

	return r
}
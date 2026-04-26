package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/swaggo/http-swagger/v2"
	_ "test/src/docs"
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type createSubReq struct {
	Service   string `json:"service_name"`
	Price     int    `json:"price"`
	UserID    string `json:"user_id"`
	StartDate string `json:"start_date"`
}

type updateSubReq struct {
	ID      string `json:"id"`
	Service string `json:"service_name"`
	Price   int    `json:"price"`
}

type subResponse struct {
	ID        string    `json:"id"`
	Service   string    `json:"service"`
	Price     int       `json:"price"`
	UserId    string    `json:"user_id"`
	StartDate time.Time `json:"start_date"`
}

// @Summary Create Subscription
// @Description Create a new subscription.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param sub body createSubReq true "Subscription Data"
// @Success 201 {object} subResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/create_sub [post]
func createSubHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: POST /api/create_sub")
	if r.Method != http.MethodPost {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Error reading request body:", err)
		http.Error(w, "Error reading request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req createSubReq
	err = json.Unmarshal(body, &req)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		http.Error(w, "Error parsing JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		log.Println("Error: Invalid user ID")
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		log.Println("Error: Invalid date format")
		http.Error(w, "Invalid date format, use MM-2006", http.StatusBadRequest)
		return
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = CreateSub(database, req.Service, req.Price, userId, startDate)
	if err != nil {
		log.Println("Error creating subscription:", err)
		http.Error(w, "Error creating subscription: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 201 Created")
	w.WriteHeader(http.StatusCreated)
}

// @Summary Read Subscription
// @Description Get a subscription by ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id query string true "Subscription ID"
// @Success 200 {object} subResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/read_sub [get]
func readSubHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: GET /api/read_sub")
	if r.Method != http.MethodGet {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	subIdStr := r.URL.Query().Get("id")
	subId, err := uuid.Parse(subIdStr)
	if err != nil {
		log.Println("Error: Invalid subscription ID")
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sub, err := ReadSub(database, subId)
	if err != nil {
		log.Println("Error reading subscription:", err)
		http.Error(w, "Error reading subscription: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 200 OK")
	json.NewEncoder(w).Encode(sub)
}

// @Summary Update Subscription
// @Description Update an existing subscription.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param sub body updateSubReq true "Subscription Data"
// @Success 200 {object} ErrorResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/update_sub [put]
func updateSubHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: PUT /api/update_sub")
	if r.Method != http.MethodPut {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Error reading request body:", err)
		http.Error(w, "Error reading request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req updateSubReq
	err = json.Unmarshal(body, &req)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		http.Error(w, "Error parsing JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	subId, err := uuid.Parse(req.ID)
	if err != nil {
		log.Println("Error: Invalid subscription ID")
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = UpdateSub(database, subId, req.Service, req.Price)
	if err != nil {
		log.Println("Error updating subscription:", err)
		http.Error(w, "Error updating subscription: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 200 OK")
	w.WriteHeader(http.StatusOK)
}

// @Summary Delete Subscription
// @Description Delete a subscription by ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id query string true "Subscription ID"
// @Success 200 {object} ErrorResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/delete_sub [delete]
func deleteSubHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: DELETE /api/delete_sub")
	if r.Method != http.MethodDelete {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	subIdStr := r.URL.Query().Get("id")
	subId, err := uuid.Parse(subIdStr)
	if err != nil {
		log.Println("Error: Invalid subscription ID")
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = DeleteSub(database, subId)
	if err != nil {
		log.Println("Error deleting subscription:", err)
		http.Error(w, "Error deleting subscription: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 200 OK")
	w.WriteHeader(http.StatusOK)
}

// @Summary List Subscriptions
// @Description List subscriptions with pagination.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param n query int false "Number of results"
// @Param offset query int false "Offset"
// @Success 200 {array} subResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/list_sub [get]
func listSubsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: GET /api/list_sub")
	if r.Method != http.MethodGet {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	nStr := r.URL.Query().Get("n")
	offsetStr := r.URL.Query().Get("offset")
	var n int = 10
	var offset int = 0
	if nStr != "" {
		n, _ = strconv.Atoi(nStr)
	}
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	subs, err := ListSubs(database, n, offset)
	if err != nil {
		log.Println("Error listing subscriptions:", err)
		http.Error(w, "Error listing subscriptions: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 200 OK")
	json.NewEncoder(w).Encode(subs)
}

// @Summary Sum of Subscriptions
// @Description Calculate sum of subscriptions within a date range.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param start_date query string true "Start date (MM-YYYY)"
// @Param end_date query string true "End date (MM-YYYY)"
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service name"
// @Success 200 {object} map[string]int
// @Failure 400 {object} ErrorResponse
// @Router /api/sum [get]
func sumOfSubscriptionsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: GET /api/sum")
	if r.Method != http.MethodGet {
		log.Println("Error: Invalid request method")
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	userIdStr := r.URL.Query().Get("user_id")
	service := r.URL.Query().Get("service_name")

	startDate, err := time.Parse("01-2006", startDateStr)
	if err != nil {
		log.Println("Error: Invalid start date format")
		http.Error(w, "Invalid start date format, use MM-YYYY", http.StatusBadRequest)
		return
	}

	endDate, err := time.Parse("01-2006", endDateStr)
	if err != nil {
		log.Println("Error: Invalid end date format")
		http.Error(w, "Invalid end date format, use MM-YYYY", http.StatusBadRequest)
		return
	}

	database, err := Connect()
	if err != nil {
		log.Println("Error connecting to database:", err)
		http.Error(w, "Error connecting to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sum, err := CalcSum(database, startDate, endDate, userIdStr, service)
	if err != nil {
		log.Println("Error calculating sum:", err)
		http.Error(w, "Error calculating sum: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Response: 200 OK")
	json.NewEncoder(w).Encode(map[string]int{"sum": sum})
}

// @Summary Health Check
// @Description Check API health status.
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/health [get]
func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: GET /api/health")
	log.Println("Response: 200 OK")
	json.NewEncoder(w).Encode(map[string]string{"health": "ok"})
}

func main() {
	log.Println("Starting server on :4321")
	http.HandleFunc("/api/health", healthHandler)
	log.Println("Registered handler: GET /api/health")
	http.HandleFunc("/api/create_sub", createSubHandler)
	log.Println("Registered handler: POST /api/create_sub")
	http.HandleFunc("/api/read_sub", readSubHandler)
	log.Println("Registered handler: GET /api/read_sub")
	http.HandleFunc("/api/update_sub", updateSubHandler)
	log.Println("Registered handler: PUT /api/update_sub")
	http.HandleFunc("/api/delete_sub", deleteSubHandler)
	log.Println("Registered handler: DELETE /api/delete_sub")
	http.HandleFunc("/api/list_sub", listSubsHandler)
	log.Println("Registered handler: GET /api/list_sub")
	http.HandleFunc("/api/sum", sumOfSubscriptionsHandler)
	log.Println("Registered handler: GET /api/sum")
	http.Handle("/swagger/", httpSwagger.WrapHandler)
	log.Println("Registered handler: GET /swagger/*")
	log.Fatal(http.ListenAndServe(":4321", nil))
}

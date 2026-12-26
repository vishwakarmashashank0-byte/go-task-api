// Advanced Go Task API - learning project (currently learning backend development).
// JWT (HS256) concept, validation, pagination/search, consistent error handling.
// Run: go run main.go -> http://localhost:8081/health
// Demo login: demo@example.com / demo1234
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
	Priority string `json:"priority"`
}
type TaskInput struct {
	Title *string `json:"title"`
	Done *bool `json:"done"`
	Priority *string `json:"priority"`
}

var secret = envOr("JWT_SECRET", "dev-secret-change-me")
var mu sync.Mutex
var tasks = []Task{{1, "Learn Go backend", false, "high"}, {2, "Practice JWT auth", false, "medium"}}
var nextID = 3

func envOr(key, fallback string) string { if v := os.Getenv(key); v != "" { return v }; return fallback }
func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
func signJWT(email string) string {
	head := b64([]byte(`{"alg":"HS256","typ":"JWT"}`))
	body := b64([]byte(fmt.Sprintf(`{"sub":%q,"role":"learner","exp":%d}`, email, time.Now().Add(time.Hour).Unix())))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(head + "." + body))
	return head + "." + body + "." + b64(mac.Sum(nil))
}
func verifyJWT(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 { return false }
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal([]byte(b64(mac.Sum(nil))), []byte(parts[2])) { return false }
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil { return false }
	var claims struct{ Exp int64 `json:"exp"` }
	return json.Unmarshal(payload, &claims) == nil && claims.Exp > time.Now().Unix()
}
func validateTask(in TaskInput, partial bool) []string {
	var errors []string
	if !partial || in.Title != nil {
		if in.Title == nil || len(strings.TrimSpace(*in.Title)) < 3 || len(strings.TrimSpace(*in.Title)) > 100 {
			errors = append(errors, "title must be 3-100 characters")
		}
	}
	if in.Priority != nil && *in.Priority != "low" && *in.Priority != "medium" && *in.Priority != "high" {
		errors = append(errors, "priority must be low, medium or high")
	}
	return errors
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, message string, details any) {
	writeJSON(w, status, map[string]any{"error": map[string]any{"code": code, "message": message, "details": details}})
}
func authorized(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	return strings.HasPrefix(auth, "Bearer ") && verifyJWT(strings.TrimPrefix(auth, "Bearer "))
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions { writeJSON(w, 204, map[string]any{}); return }
	mu.Lock(); defer mu.Unlock()
	switch {
	case r.URL.Path == "/health" && r.Method == "GET":
		writeJSON(w, 200, map[string]any{"status": "UP", "service": "go-task-api"})
	case r.URL.Path == "/api/auth/login" && r.Method == "POST":
		var in struct{ Email, Password string }
		if json.NewDecoder(r.Body).Decode(&in) != nil { writeError(w, 400, "BAD_JSON", "Invalid JSON body", nil); return }
		// JSON keys are case-insensitive in Go decoding for exported fields.
		if in.Email == "demo@example.com" && in.Password == "demo1234" {
			writeJSON(w, 200, map[string]any{"token": signJWT(in.Email)})
		} else { writeError(w, 401, "INVALID_CREDENTIALS", "Invalid email or password", nil) }
	case r.URL.Path == "/api/tasks" && r.Method == "GET":
		q := strings.ToLower(r.URL.Query().Get("q"))
		done := r.URL.Query().Get("done")
		page, _ := strconv.Atoi(r.URL.Query().Get("page")); if page < 1 { page = 1 }
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit")); if limit < 1 { limit = 10 }; if limit > 50 { limit = 50 }
		items := []Task{}
		for _, t := range tasks {
			if strings.Contains(strings.ToLower(t.Title), q) && (done == "" || strconv.FormatBool(t.Done) == done) { items = append(items, t) }
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		total := len(items); start := (page - 1) * limit; if start > total { start = total }
		end := start + limit; if end > total { end = total }
		pages := (total + limit - 1) / limit; if pages < 1 { pages = 1 }
		writeJSON(w, 200, map[string]any{"data": items[start:end], "pagination": map[string]any{"page": page, "limit": limit, "total": total, "pages": pages}})
	case r.URL.Path == "/api/tasks" && r.Method == "POST":
		if !authorized(r) { writeError(w, 401, "UNAUTHORIZED", "Valid Bearer JWT required", nil); return }
		var in TaskInput
		if json.NewDecoder(r.Body).Decode(&in) != nil { writeError(w, 400, "BAD_JSON", "Invalid JSON body", nil); return }
		if errs := validateTask(in, false); len(errs) > 0 { writeError(w, 422, "VALIDATION_ERROR", "Validation failed", errs); return }
		task := Task{ID: nextID, Title: strings.TrimSpace(*in.Title), Priority: "medium"}
		nextID++
		if in.Done != nil { task.Done = *in.Done }
		if in.Priority != nil { task.Priority = *in.Priority }
		tasks = append(tasks, task)
		writeJSON(w, 201, task)
	case strings.HasPrefix(r.URL.Path, "/api/tasks/"):
		id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/tasks/"))
		idx := -1
		for i, t := range tasks { if t.ID == id { idx = i } }
		if r.Method == "GET" {
			if idx < 0 { writeError(w, 404, "NOT_FOUND", "Task not found", nil) } else { writeJSON(w, 200, tasks[idx]) }
			return
		}
		if !authorized(r) { writeError(w, 401, "UNAUTHORIZED", "Valid Bearer JWT required", nil); return }
		if idx < 0 { writeError(w, 404, "NOT_FOUND", "Task not found", nil); return }
		if r.Method == "DELETE" {
			tasks = append(tasks[:idx], tasks[idx+1:]...)
			writeJSON(w, 200, map[string]any{"deleted": true, "id": id})
		} else if r.Method == "PUT" {
			var in TaskInput
			if json.NewDecoder(r.Body).Decode(&in) != nil { writeError(w, 400, "BAD_JSON", "Invalid JSON body", nil); return }
			if errs := validateTask(in, true); len(errs) > 0 { writeError(w, 422, "VALIDATION_ERROR", "Validation failed", errs); return }
			if in.Title != nil { tasks[idx].Title = strings.TrimSpace(*in.Title) }
			if in.Done != nil { tasks[idx].Done = *in.Done }
			if in.Priority != nil { tasks[idx].Priority = *in.Priority }
			writeJSON(w, 200, tasks[idx])
		} else { writeError(w, 405, "METHOD_NOT_ALLOWED", "Method not allowed", nil) }
	default:
		writeError(w, 404, "NOT_FOUND", "Route not found", nil)
	}
}

func main() {
	port := envOr("PORT", "8081")
	fmt.Println("Go Task API on http://localhost:" + port)
	http.ListenAndServe("0.0.0.0:"+port, http.HandlerFunc(handler))
}

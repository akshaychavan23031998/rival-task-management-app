package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"rival-task-management-backend/internal/database"
	"rival-task-management-backend/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var router *gin.Engine

func TestMain(m *testing.M) {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	testDatabaseURL := os.Getenv("TEST_DATABASE_URL")
	if testDatabaseURL == "" {
		panic("TEST_DATABASE_URL is required in .env")
	}

	if os.Getenv("JWT_SECRET") == "" {
		_ = os.Setenv("JWT_SECRET", "test_secret_key")
	}

	gin.SetMode(gin.TestMode)

	database.Connect(testDatabaseURL)
	database.AutoMigrate()

	router = gin.Default()
	routes.RegisterRoutes(router)

	code := m.Run()
	os.Exit(code)
}

func clearDatabase(t *testing.T) {
	t.Helper()

	err := database.DB.Exec(`
		TRUNCATE TABLE activity_logs, task_attachments, tasks, users 
		RESTART IDENTITY CASCADE
	`).Error

	if err != nil {
		t.Fatalf("failed to clear test database: %v", err)
	}
}

func performRequest(method string, path string, body interface{}, cookie *http.Cookie) *httptest.ResponseRecorder {
	var requestBody bytes.Buffer

	if body != nil {
		_ = json.NewEncoder(&requestBody).Encode(body)
	}

	req, _ := http.NewRequest(method, path, &requestBody)
	req.Header.Set("Content-Type", "application/json")

	if cookie != nil {
		req.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	return recorder
}

func getAuthCookie(t *testing.T, recorder *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "token" {
			return cookie
		}
	}

	t.Fatal("auth token cookie not found")
	return nil
}

func signupAndGetCookie(t *testing.T) *http.Cookie {
	t.Helper()

	payload := map[string]string{
		"name":     "Test User",
		"email":    "test@example.com",
		"password": "123456",
	}

	recorder := performRequest(http.MethodPost, "/api/auth/signup", payload, nil)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected signup status 201, got %d. Body: %s", recorder.Code, recorder.Body.String())
	}

	return getAuthCookie(t, recorder)
}

func getTaskIDFromResponse(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var response map[string]interface{}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Fatal("data object not found in response")
	}

	task, ok := data["task"].(map[string]interface{})
	if !ok {
		t.Fatal("task object not found in response")
	}

	taskID, ok := task["id"].(string)
	if !ok || taskID == "" {
		t.Fatal("task id not found in response")
	}

	return taskID
}

func TestHealthCheck(t *testing.T) {
	recorder := performRequest(http.MethodGet, "/api/health", nil, nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
}

func TestSignupLoginAndMe(t *testing.T) {
	clearDatabase(t)

	signupPayload := map[string]string{
		"name":     "Akshay Chavan",
		"email":    "akshay.test@example.com",
		"password": "123456",
	}

	signupRecorder := performRequest(http.MethodPost, "/api/auth/signup", signupPayload, nil)

	if signupRecorder.Code != http.StatusCreated {
		t.Fatalf("expected signup status 201, got %d. Body: %s", signupRecorder.Code, signupRecorder.Body.String())
	}

	signupCookie := getAuthCookie(t, signupRecorder)

	meRecorder := performRequest(http.MethodGet, "/api/auth/me", nil, signupCookie)

	if meRecorder.Code != http.StatusOK {
		t.Fatalf("expected me status 200, got %d. Body: %s", meRecorder.Code, meRecorder.Body.String())
	}

	loginPayload := map[string]string{
		"email":    "akshay.test@example.com",
		"password": "123456",
	}

	loginRecorder := performRequest(http.MethodPost, "/api/auth/login", loginPayload, nil)

	if loginRecorder.Code != http.StatusOK {
		t.Fatalf("expected login status 200, got %d. Body: %s", loginRecorder.Code, loginRecorder.Body.String())
	}
}

func TestProtectedTaskCRUD(t *testing.T) {
	clearDatabase(t)

	cookie := signupAndGetCookie(t)

	createPayload := map[string]string{
		"title":       "Write backend tests",
		"description": "Add meaningful API tests for the task management app",
		"status":      "TODO",
		"priority":    "HIGH",
		"dueDate":     "2026-06-30",
	}

	createRecorder := performRequest(http.MethodPost, "/api/tasks", createPayload, cookie)

	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("expected create task status 201, got %d. Body: %s", createRecorder.Code, createRecorder.Body.String())
	}

	taskID := getTaskIDFromResponse(t, createRecorder)

	listRecorder := performRequest(http.MethodGet, "/api/tasks?page=1&limit=5&search=backend&status=TODO&sortBy=dueDate&order=asc", nil, cookie)

	if listRecorder.Code != http.StatusOK {
		t.Fatalf("expected list tasks status 200, got %d. Body: %s", listRecorder.Code, listRecorder.Body.String())
	}

	updatePayload := map[string]string{
		"status":   "IN_PROGRESS",
		"priority": "MEDIUM",
		"dueDate":  "2026-07-01",
	}

	updateRecorder := performRequest(http.MethodPatch, "/api/tasks/"+taskID, updatePayload, cookie)

	if updateRecorder.Code != http.StatusOK {
		t.Fatalf("expected update task status 200, got %d. Body: %s", updateRecorder.Code, updateRecorder.Body.String())
	}

	completeRecorder := performRequest(http.MethodPatch, "/api/tasks/"+taskID+"/complete", nil, cookie)

	if completeRecorder.Code != http.StatusOK {
		t.Fatalf("expected complete task status 200, got %d. Body: %s", completeRecorder.Code, completeRecorder.Body.String())
	}

	activityRecorder := performRequest(http.MethodGet, "/api/tasks/"+taskID+"/activity", nil, cookie)

	if activityRecorder.Code != http.StatusOK {
		t.Fatalf("expected activity status 200, got %d. Body: %s", activityRecorder.Code, activityRecorder.Body.String())
	}

	deleteRecorder := performRequest(http.MethodDelete, "/api/tasks/"+taskID, nil, cookie)

	if deleteRecorder.Code != http.StatusOK {
		t.Fatalf("expected delete task status 200, got %d. Body: %s", deleteRecorder.Code, deleteRecorder.Body.String())
	}

	getDeletedRecorder := performRequest(http.MethodGet, "/api/tasks/"+taskID, nil, cookie)

	if getDeletedRecorder.Code != http.StatusNotFound {
		t.Fatalf("expected deleted task status 404, got %d. Body: %s", getDeletedRecorder.Code, getDeletedRecorder.Body.String())
	}
}

func TestProtectedRouteWithoutAuth(t *testing.T) {
	clearDatabase(t)

	recorder := performRequest(http.MethodGet, "/api/tasks", nil, nil)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized status 401, got %d. Body: %s", recorder.Code, recorder.Body.String())
	}
}

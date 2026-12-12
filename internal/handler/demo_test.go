package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gin-hello-world/internal/database"
	"gin-hello-world/internal/model"
	"gin-hello-world/internal/service"

	"github.com/gin-gonic/gin"
)

func TestDemoHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	db, err := database.OpenSQLite(":memory:", logger)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	demo := service.NewDemoService(db, logger)
	defer demo.Close()
	h := NewDemoHandler(demo, logger)
	router := gin.New()
	router.POST("/demo/tasks", h.SubmitTask)
	router.GET("/demo/tasks/:id", h.GetTask)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(recorder, req)
		return recorder
	}
	for _, body := range []string{`{}`, `{"message":"   "}`, `{"message":42}`, `{`,
		`{"message":"` + strings.Repeat("a", 1001) + `"}`} {
		response := request(http.MethodPost, "/demo/tasks", body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("invalid body: got %d, body %s", response.Code, response.Body)
		}
	}
	for _, id := range []string{"0", "-1", "abc", "18446744073709551616"} {
		response := request(http.MethodGet, "/demo/tasks/"+id, "")
		if response.Code != http.StatusBadRequest {
			t.Errorf("id %s: got %d", id, response.Code)
		}
	}
	if response := request(http.MethodGet, "/demo/tasks/999", ""); response.Code != http.StatusNotFound {
		t.Fatalf("missing task: got %d", response.Code)
	}
	response := request(http.MethodPost, "/demo/tasks", `{"message":"hello gin"}`)
	if response.Code != http.StatusAccepted {
		t.Fatalf("submit: got %d, body %s", response.Code, response.Body)
	}
	var result struct {
		Data model.DemoTask `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.ID == 0 || result.Data.Status != "pending" {
		t.Fatalf("unexpected accepted task: %+v", result.Data)
	}
	demo.Close()
	response = request(http.MethodGet, fmt.Sprintf("/demo/tasks/%d", result.Data.ID), "")
	if response.Code != http.StatusOK {
		t.Fatalf("get: got %d, body %s", response.Code, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.Status != "completed" || result.Data.Result != "HELLO GIN" {
		t.Fatalf("unexpected completed task: %+v", result.Data)
	}
	if response := request(http.MethodPost, "/demo/tasks", `{"message":"after close"}`); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("closed service: got %d", response.Code)
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"archive-rescue-go-ops/internal/interview"
)

func TestHandler(t *testing.T) {
	bank, err := interview.DefaultBank()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "rescue operations game", path: "/", wantStatus: http.StatusOK, wantBody: "Archive Rescue: Go Ops"},
		{name: "health check", path: "/healthz", wantStatus: http.StatusNoContent},
		{name: "interview game page", path: "/interview.html", wantStatus: http.StatusOK, wantBody: "Go Interview Simulator"},
		{name: "interview config", path: "/api/interview/config", wantStatus: http.StatusOK, wantBody: "concurrency"},
		{name: "worker pool source", path: "/source/internal/workerpool/pool.go", wantStatus: http.StatusOK, wantBody: "func Run("},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			res := httptest.NewRecorder()
			newHandler(bank, interview.RubricEvaluator{}).ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(res.Body.String(), tt.wantBody) {
				t.Fatalf("body does not contain %q", tt.wantBody)
			}
		})
	}
}

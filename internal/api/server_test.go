package api_test

import (
	"bytes"
	"example.com/calibration-orchestrator/internal/api"
	"example.com/calibration-orchestrator/internal/service"
	"example.com/calibration-orchestrator/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPFlow(t *testing.T) {
	server := api.New(service.New(store.NewMemory()))
	request := httptest.NewRequest(http.MethodPost, "/v1/instruments", bytes.NewBufferString(`{"code":"HTTP-1","label":"Bench","site":"north"}`))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("instrument status=%d", response.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/campaigns", bytes.NewBufferString(`{"instrument_code":"HTTP-1","operator":"Ari"}`))
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("campaign status=%d", response.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/health", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("health status=%d", response.Code)
	}
}

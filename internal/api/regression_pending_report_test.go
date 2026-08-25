package api_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "example.com/calibration-orchestrator/internal/api"
    "example.com/calibration-orchestrator/internal/service"
    "example.com/calibration-orchestrator/internal/store"
)

func TestPendingCampaignReportDoesNotPanic(t *testing.T) {
    server := api.New(service.New(store.NewMemory()))
    call := func(method, path, body string) *httptest.ResponseRecorder {
        request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
        response := httptest.NewRecorder()
        server.ServeHTTP(response, request)
        return response
    }
    call(http.MethodPost, "/v1/instruments", `{"code":"PANIC-1","label":"spectrometer","site":"lab"}`)
    created := call(http.MethodPost, "/v1/campaigns", `{"instrument_code":"PANIC-1","operator":"engineer"}`)
    var campaign struct { ID string `json:"id"` }
    if err := json.Unmarshal(created.Body.Bytes(), &campaign); err != nil { t.Fatal(err) }
    for _, channel := range []string{"thermal", "vibration", "optical"} {
        response := call(http.MethodPost, "/v1/campaigns/"+campaign.ID+"/measurements", `{"channel":"`+channel+`","value":1}`)
        if response.Code != http.StatusCreated { t.Fatalf("capture %s status=%d body=%s", channel, response.Code, response.Body.String()) }
    }
    defer func() { if recovered := recover(); recovered != nil { t.Fatalf("pending report panicked: %v", recovered) } }()
    response := call(http.MethodGet, "/v1/reports/campaigns/"+campaign.ID, "")
    if response.Code != http.StatusOK { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}

func TestReviewedCampaignReportStillIncludesSnapshot(t *testing.T) {
    server := api.New(service.New(store.NewMemory()))
    call := func(method, path, body string) *httptest.ResponseRecorder { request := httptest.NewRequest(method, path, bytes.NewBufferString(body)); response := httptest.NewRecorder(); server.ServeHTTP(response, request); return response }
    call(http.MethodPost, "/v1/instruments", `{"code":"PANIC-2","label":"spectrometer","site":"lab"}`)
    created := call(http.MethodPost, "/v1/campaigns", `{"instrument_code":"PANIC-2","operator":"engineer"}`)
    var campaign struct { ID string `json:"id"` }; _ = json.Unmarshal(created.Body.Bytes(), &campaign)
    for _, channel := range []string{"thermal", "vibration", "optical"} { call(http.MethodPost, "/v1/campaigns/"+campaign.ID+"/measurements", `{"channel":"`+channel+`","value":1}`) }
    reviewed := call(http.MethodPost, "/v1/campaigns/"+campaign.ID+"/review", `{"reviewer":"lead","approved":true}`)
    if reviewed.Code != http.StatusOK { t.Fatalf("review status=%d", reviewed.Code) }
    response := call(http.MethodGet, "/v1/reports/campaigns/"+campaign.ID, "")
    if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"reviewer":"lead"`)) { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}

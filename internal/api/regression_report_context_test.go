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

func newContextReportServer(t *testing.T) (*api.Server, func(string, string, string) *httptest.ResponseRecorder, string) {
    t.Helper()
    server := api.New(service.New(store.NewMemory()))
    call := func(method, path, body string) *httptest.ResponseRecorder { request := httptest.NewRequest(method, path, bytes.NewBufferString(body)); response := httptest.NewRecorder(); server.ServeHTTP(response, request); return response }
    if response := call(http.MethodPost, "/v1/instruments", `{"code":"CTX-1","label":"detector","site":"beamline"}`); response.Code != http.StatusCreated { t.Fatalf("instrument=%d", response.Code) }
    created := call(http.MethodPost, "/v1/campaigns", `{"instrument_code":"CTX-1","operator":"engineer"}`)
    var campaign struct { ID string `json:"id"` }
    if err := json.Unmarshal(created.Body.Bytes(), &campaign); err != nil { t.Fatal(err) }
    for _, channel := range []string{"thermal", "vibration", "optical"} { if response := call(http.MethodPost, "/v1/campaigns/"+campaign.ID+"/measurements", `{"channel":"`+channel+`","value":1}`); response.Code != http.StatusCreated { t.Fatalf("capture=%d", response.Code) } }
    return server, call, campaign.ID
}

func TestReportRouteKeepsRequestContextAlive(t *testing.T) {
    _, call, id := newContextReportServer(t)
    response := call(http.MethodGet, "/v1/reports/campaigns/"+id, "")
    if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"events"`)) { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}

func TestReviewedReportRouteKeepsTimelineVisible(t *testing.T) {
    _, call, id := newContextReportServer(t)
    if response := call(http.MethodPost, "/v1/campaigns/"+id+"/review", `{"reviewer":"lead","approved":true}`); response.Code != http.StatusOK { t.Fatalf("review=%d", response.Code) }
    response := call(http.MethodGet, "/v1/reports/campaigns/"+id, "")
    if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"reviewer":"lead"`)) { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}

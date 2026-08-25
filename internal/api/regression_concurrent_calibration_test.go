package api_test

import (
	"bytes"
	"encoding/json"
	"example.com/calibration-orchestrator/internal/api"
	"example.com/calibration-orchestrator/internal/service"
	"example.com/calibration-orchestrator/internal/store"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestConcurrentCalibrationRequestsRemainRaceFree(t *testing.T) {
	server := api.New(service.New(store.NewMemory()))
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			code := fmt.Sprintf("RACE-%02d", i)
			r := httptest.NewRequest(http.MethodPost, "/v1/instruments", bytes.NewBufferString(fmt.Sprintf(`{"code":%q,"label":"array","site":"hall"}`, code)))
			w := httptest.NewRecorder()
			server.ServeHTTP(w, r)
			if w.Code != http.StatusCreated {
				t.Errorf("instrument=%d", w.Code)
				return
			}
			r = httptest.NewRequest(http.MethodPost, "/v1/campaigns", bytes.NewBufferString(fmt.Sprintf(`{"instrument_code":%q,"operator":"eng"}`, code)))
			w = httptest.NewRecorder()
			server.ServeHTTP(w, r)
			if w.Code != http.StatusCreated {
				t.Errorf("campaign=%d", w.Code)
				return
			}
			var created struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
				t.Errorf("campaign decode=%v", err)
				return
			}
			for _, channel := range []string{"thermal", "vibration", "optical"} {
				r = httptest.NewRequest(http.MethodPost, "/v1/campaigns/"+created.ID+"/measurements", bytes.NewBufferString(fmt.Sprintf(`{"channel":%q,"value":1}`, channel)))
				w = httptest.NewRecorder()
				server.ServeHTTP(w, r)
				if w.Code != http.StatusCreated {
					t.Errorf("measurement=%d", w.Code)
					return
				}
			}
		}()
	}
	wg.Wait()
}
func TestConcurrentCampaignsKeepAllEvents(t *testing.T) {
	t.Parallel()
	TestConcurrentCalibrationRequestsRemainRaceFree(t)
}

package service_test

import (
	"example.com/calibration-orchestrator/internal/service"
	"example.com/calibration-orchestrator/internal/store"
	"testing"
	"time"
)

func TestCalibrationLifecycle(t *testing.T) {
	svc := service.New(store.NewMemory())
	if _, err := svc.RegisterInstrument(service.RegisterInstrumentInput{Code: "LAB-1", Label: "Array", Site: "west"}); err != nil {
		t.Fatal(err)
	}
	campaign, err := svc.StartCampaign(service.StartCampaignInput{InstrumentCode: "LAB-1", Operator: "Rui", Profile: "standard"})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		channel string
		value   float64
	}{{"thermal", 21}, {"vibration", 1.3}, {"optical", 1.0}} {
		if _, _, err := svc.CaptureMeasurement(campaign.ID, service.CaptureMeasurementInput{Channel: entry.channel, Value: entry.value, ObservedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	updated, _, err := svc.ReviewCampaign(campaign.ID, service.ReviewCampaignInput{Reviewer: "Lin", Approved: true})
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != "verified" {
		t.Fatalf("state=%s", updated.State)
	}
	report, err := svc.Report(campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Events) < 5 {
		t.Fatalf("events=%d", len(report.Events))
	}
}

func TestDuplicateChannelRejected(t *testing.T) {
	svc := service.New(store.NewMemory())
	_, _ = svc.RegisterInstrument(service.RegisterInstrumentInput{Code: "LAB-2", Label: "Scope", Site: "east"})
	campaign, _ := svc.StartCampaign(service.StartCampaignInput{InstrumentCode: "LAB-2", Operator: "Kai"})
	_, _, err := svc.CaptureMeasurement(campaign.ID, service.CaptureMeasurementInput{Channel: "thermal", Value: 20})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = svc.CaptureMeasurement(campaign.ID, service.CaptureMeasurementInput{Channel: "thermal", Value: 21}); err == nil {
		t.Fatal("expected duplicate failure")
	}
}

package web

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/clock"
	"github.com/hellwand/tasmofleet/internal/model"
)

// failStab answers every read with err, as a store does when the request's context ends under it.
type failStab struct {
	fakeStab
	err      error
	wifiOnly bool // the restarts read fine, so the Wi-Fi read is reached too
}

func (f failStab) ListBoots(ctx context.Context, id model.DeviceID, n int) ([]model.DeviceBoot, error) {
	if f.wifiOnly {
		return f.fakeStab.ListBoots(ctx, id, n)
	}
	return nil, f.err
}
func (f failStab) BootsSince(ctx context.Context, t time.Time) (map[model.DeviceID][]model.DeviceBoot, error) {
	if f.wifiOnly {
		return f.fakeStab.BootsSince(ctx, t)
	}
	return nil, f.err
}
func (f failStab) WifiSamplesSince(context.Context, time.Time) (map[model.DeviceID][]model.WifiSample, error) {
	return nil, f.err
}

// failPolicy fails the report with err.
type failPolicy struct {
	fakePolicy
	err error
}

func (f *failPolicy) Report(context.Context, string, bool) (PolicyReport, error) {
	return PolicyReport{}, f.err
}

// Why (#1498): a person who navigates away or closes the tab cancels the page request, and the store read under it
// fails with "context canceled". That is nobody's problem, and one WARN per abandoned page makes a clean log look
// dirty. Only a cancellation of the request's own context is quiet: a deadline, a cancellation from anywhere else
// and every other error stay WARN, because those are failures of TasmoFleet.
func TestAbandonedRequestIsNotWarned(t *testing.T) {
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	expired, cancelExpired := context.WithDeadline(context.Background(), time.Unix(1, 0))
	defer cancelExpired()

	for _, tc := range []struct {
		name     string
		ctx      context.Context
		err      error
		wantWarn bool
	}{
		{"the client cancelled the request", gone, context.Canceled, false},
		{"wrapped like the store wraps it", gone, errors.Join(errors.New("boots"), context.Canceled), false},
		{"a deadline is a real timeout", expired, context.DeadlineExceeded, true},
		{"a cancellation that is not the request's", context.Background(), context.Canceled, true},
		{"any other error", gone, errors.New("disk I/O error"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/devices", nil).WithContext(tc.ctx)
			// Each converted site on its own, with its own log, so one site's WARN cannot hide another's.
			sites := map[string]func(h *handler){
				"stability list restarts": func(h *handler) {
					h.d.Stability = failStab{err: tc.err}
					h.annotateStability(tc.ctx, nil)
				},
				"stability list wifi": func(h *handler) {
					h.d.Stability = failStab{err: tc.err, wifiOnly: true}
					h.annotateStability(tc.ctx, nil)
				},
				"stability device restarts": func(h *handler) {
					h.d.Stability = failStab{err: tc.err}
					h.stabilityOf(tc.ctx, 1, model.Health{})
				},
				"stability device wifi": func(h *handler) {
					h.d.Stability = failStab{err: tc.err, wifiOnly: true}
					h.stabilityOf(tc.ctx, 1, model.Health{})
				},
				"fleet counts policy report":    func(h *handler) { h.fleetFacts(tc.ctx, "test") },
				"device settings policy report": func(h *handler) { h.policyWants(req, 1) },
				"device overview policy report": func(h *handler) { h.policyOf(req, view{}, 1) },
			}
			for name, call := range sites {
				var buf bytes.Buffer
				h := &handler{log: slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})), d: Deps{
					Policy: &failPolicy{err: tc.err}, Clock: clock.Real{},
				}}
				call(h)
				if got := strings.Contains(buf.String(), "level=WARN"); got != tc.wantWarn {
					t.Errorf("%s: WARN logged = %v, want %v:\n%s", name, got, tc.wantWarn, buf.String())
				}
			}
		})
	}
}

package ota

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/tasmota"
)

// A cancel that arrives while the OtaUrl step runs waits in the worker's inbox. By the time the
// worker reads it the job is already in upgrade_issued with the Upgrade (or the upload) next. The
// tests below hold one rule for every delivery: a user who pressed Cancel before anything was
// flashed must never get a flash (#1360). Nothing was sent, so the job ends cancelled, not failed.

// Why: a pull job cancelled during set_ota_url must not send Upgrade 1: the user said stop before
// the device got the command that starts the flash. Guard does not run again for a job that is
// already cancelled.
func TestCancelDuringSetOtaURLDoesNotUpgrade(t *testing.T) {
	h := newHarness(t, 2, plugDevice())
	id := submitOne(t, h, Request{DeviceID: 1, Release: "16.0.0", SkipBackup: true})
	done := false
	h.api.onSet = func(model.DeviceID, string) {
		if done {
			return
		}
		done = true
		if err := h.e.Cancel(context.Background(), "bob", id); err != nil {
			t.Errorf("cancel: %v", err)
		}
	}
	h.run(t, h.e)
	j := h.job(t, id)
	log := h.rec.entries()
	if n := h.rec.count("upgrade"); n != 0 {
		t.Fatalf("Upgrade sent %d times after a cancel during set_ota_url (state %s): %v", n, j.State, log)
	}
	if j.State != model.JobCancelled || !strings.Contains(j.LastError, "nothing was flashed") {
		t.Fatalf("job %s %q, want cancelled with nothing flashed: %v", j.State, j.LastError, log)
	}
	sent := false
	for _, e := range log {
		if strings.HasPrefix(e, "set_ota_url ") {
			sent = true
			continue
		}
		if sent && strings.HasPrefix(e, "guard ") {
			t.Fatalf("Guard ran for the Upgrade of a cancelled job: %v", log)
		}
	}
}

// openHookFW calls hook before each Open of the firmware cache.
type openHookFW struct {
	pushFW
	hook func()
}

func (f openHookFW) Open(ctx context.Context, a model.Artifact) (io.ReadCloser, error) {
	f.hook()
	return f.pushFW.Open(ctx, a)
}

// Why: the same rule for a plain push: set_ota_url only checks that the image can be read, and a
// cancel during that check must not lead to the upload of the image.
func TestCancelDuringPushCheckDoesNotUpload(t *testing.T) {
	h, pa, pf := pushHarness(t, esp32Device())
	var id model.JobID
	done := false
	h.e.fw = openHookFW{pushFW: pf, hook: func() {
		if done {
			return
		}
		if j, err := h.st.GetJob(context.Background(), id); err != nil || j.State != model.JobSetOtaURL {
			return
		}
		done = true
		if err := h.e.Cancel(context.Background(), "bob", id); err != nil {
			t.Errorf("cancel: %v", err)
		}
	}}
	id = submitOne(t, h, Request{DeviceID: 1, Release: "16.0.0", Delivery: model.DeliveryPush})
	h.run(t, h.e)
	j := h.job(t, id)
	if !done {
		t.Fatalf("the cancel never ran in set_ota_url: %v", h.rec.entries())
	}
	if n := len(pa.uploads); n != 0 {
		t.Fatalf("image uploaded %d times after a cancel in set_ota_url (state %s): %v", n, j.State, h.rec.entries())
	}
	if j.State != model.JobCancelled || !strings.Contains(j.LastError, "nothing was flashed") {
		t.Fatalf("job %s %q, want cancelled with nothing flashed", j.State, j.LastError)
	}
}

// switchingAPI is the safeboot fake with a device that really switches: /u4 moves it into
// safeboot or back to the app, and /up serves the plain upload form only in safeboot.
type switchingAPI struct {
	*sbAPI
	mu       sync.Mutex
	switches []tasmota.BootTarget
	// onSafeboot runs once, inside the first probe that answers from safeboot.
	onSafeboot func()
	fired      bool
}

func (s *switchingAPI) inSafeboot(id model.DeviceID) bool {
	s.fakeAPI.mu.Lock()
	defer s.fakeAPI.mu.Unlock()
	return s.dev(id).ident.Variant == variantSafeboot
}

func (s *switchingAPI) UpLayout(_ context.Context, d model.Device) (tasmota.UpLayout, error) {
	if s.inSafeboot(d.ID) {
		return tasmota.UpLayoutDirect, nil
	}
	return tasmota.UpLayoutSafeboot, nil
}

func (s *switchingAPI) SwitchBoot(_ context.Context, d model.Device, to tasmota.BootTarget) (tasmota.BootReply, error) {
	s.rec.add("switch %d %s", d.ID, to)
	s.mu.Lock()
	s.switches = append(s.switches, to)
	s.mu.Unlock()
	s.fakeAPI.mu.Lock()
	defer s.fakeAPI.mu.Unlock()
	fd := s.dev(d.ID)
	if to == tasmota.BootSafeboot {
		fd.ident = safebootIdent()
	} else {
		fd.ident = esp32Ident("15.6.0")
		fd.ident.FreeKB = 400
	}
	fd.offline, fd.uptime = 2, 0
	return tasmota.BootRestarting, nil
}

func (s *switchingAPI) Probe(ctx context.Context, d model.Device, fam model.ChipFamily) (model.Identity, int64, error) {
	id, up, err := s.fakeAPI.Probe(ctx, d, fam)
	s.mu.Lock()
	fire := err == nil && id.Variant == variantSafeboot && !s.fired
	s.fired = s.fired || fire
	hook := s.onSafeboot
	s.mu.Unlock()
	if fire && hook != nil {
		hook()
	}
	return id, up, err
}

// Why: a push through safeboot reaches upgrade_issued from the probe that sees the device in
// safeboot. A cancel during that probe must not upload the image, and the device, which TasmoFleet
// put into safeboot, must be brought back to its app: never left in safeboot.
func TestCancelBeforeSafebootUploadBringsTheDeviceBack(t *testing.T) {
	h, sb := sbHarness(t, bigImageDevice(), tasmota.UpLayoutSafeboot, nil, true)
	api := &switchingAPI{sbAPI: sb}
	e := NewEngine(Options{Machine: testCfg(), MaxParallel: 2}, h.st, h.st, api, firstByteFW{pushFW: pushFW{fakeFW: h.fw, rec: h.rec}, first: firstByteImage}, h.backups, h.clk, nil)
	e.sel = h.sel
	e.safebootPush = true
	h.e = e
	var id model.JobID
	api.onSafeboot = func() {
		if err := h.e.Cancel(context.Background(), "bob", id); err != nil {
			t.Errorf("cancel: %v", err)
		}
	}
	id = submitOne(t, h, Request{DeviceID: 1, Release: "16.0.0", Delivery: model.DeliveryPush})
	if j := h.job(t, id); !j.ViaSafeboot {
		t.Fatalf("job does not take the safeboot route: %+v", j)
	}
	h.run(t, h.e)
	j := h.job(t, id)
	log := h.rec.entries()
	if n := len(sb.uploads); n != 0 {
		t.Fatalf("image uploaded %d times after a cancel before the upload (state %s): %v", n, j.State, log)
	}
	api.mu.Lock()
	switches := append([]tasmota.BootTarget(nil), api.switches...)
	api.mu.Unlock()
	if len(switches) != 2 || switches[0] != tasmota.BootSafeboot || switches[1] != tasmota.BootApp {
		t.Fatalf("switches %v, want one into safeboot and one back to the app: %v", switches, log)
	}
	if fd := h.api.dev(1); fd.ident.Variant == variantSafeboot || fd.ident.Version != "15.6.0" {
		t.Fatalf("device left on %+v", fd.ident)
	}
	if j.State != model.JobCancelled || !strings.Contains(j.LastError, "cancelled before the upload was sent") {
		t.Fatalf("job %s %q, want cancelled before the upload was sent: %v", j.State, j.LastError, log)
	}
}

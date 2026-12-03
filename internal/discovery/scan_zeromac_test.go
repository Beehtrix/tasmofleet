package discovery

import (
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
)

// Why: a scan identifies a device by its MAC. An ESP32 with Wi-Fi off reports the all-zero MAC in
// Status 5; taking it as identity would collapse every such device into one proposal, and a stored
// zero MAC would later match unrelated devices (#1364). The MQTT path already refuses it.
func TestScanZeroMAC(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(tasmotaHandler(&hits, "00:00:00:00:00:00", 0))
	defer srv.Close()
	e := scanEnv(t, srv, "127.0.0.0/8")
	e.run(t)
	id, err := e.mgr.StartScan(bg, "admin", []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { st, _ := e.mgr.Scan(id); return st.State == ScanDone })
	st, _ := e.mgr.Scan(id)
	if len(st.Hits) != 1 || st.Hits[0].Outcome != outIgnored {
		t.Fatalf("scan must see the device and ignore it: hits=%+v", st.Hits)
	}
	p := mustProposals(t, e)
	if len(p) != 0 {
		t.Fatalf("zero MAC proposed: hits=%+v proposals mac=%q", st.Hits, p[0].Device.MAC)
	}
}

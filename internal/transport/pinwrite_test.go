package transport

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"testing"

	"github.com/hellwand/tasmofleet/internal/tasmota"
	"github.com/hellwand/tasmofleet/internal/testutil/flipdns"
)

// pinHost is a host at 127.0.0.2 or 127.0.0.3 that reports the stored MAC in Status 5 and records what it is sent.
type pinHost struct {
	mu    sync.Mutex
	cmnds []string
}

func (h *pinHost) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c := r.URL.Query().Get("cmnd")
	h.mu.Lock()
	h.cmnds = append(h.cmnds, c)
	h.mu.Unlock()
	if c == "Status 5" {
		_, _ = w.Write([]byte(`{"StatusNET":{"Mac":"` + storedPlugMAC + `"}}`))
		return
	}
	_, _ = w.Write([]byte(`{"Command":"Done"}`))
}

func (h *pinHost) seen() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return strings.Join(h.cmnds, "|")
}

// Why (#1461): the MAC check and the write of a device stored by hostname are two requests. If the name resolved again
// for each, a DNS answer that changes in between would send the write (an MQTT password, say) to a host that was never
// checked. The router resolves the name once for the check and the write together.
func TestTheWriteGoesToTheHostThatPassedTheMACCheckWhenTheDNSAnswerChanges(t *testing.T) {
	flipdns.Start(t)
	first, second := &pinHost{}, &pinHost{}
	port := flipdns.Pair(t, first, second)
	d := storedPlug()
	d.Address, d.Port = "plug.pin.test", port
	client := tasmota.NewHTTPClient(tasmota.Options{AllowedNetworks: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}})
	if _, err := httpRouter(client, d).Command(t.Context(), tasmota.TargetFor(d), "MqttPassword new-secret"); err != nil {
		t.Fatal(err)
	}
	if got := first.seen(); got != "Status 5|MqttPassword new-secret" {
		t.Errorf("the host that was checked received %q, want the check and the write", got)
	}
	if got := second.seen(); got != "" {
		t.Errorf("the host the name resolved to afterwards received %q: the write left the host that was checked", got)
	}
}

package transport

import (
	"context"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hellwand/tasmofleet/internal/tasmota"
)

// flipDNS starts a DNS server on loopback and makes it the process's resolver: the first A query for any name is
// answered 127.0.0.2, every later one 127.0.0.3 (a DNS answer that changed).
// The tests that call it must not run in parallel. Nothing leaves the machine.
func flipDNS(t *testing.T) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32 // the A queries so far
	go func() {
		buf := make([]byte, 512)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return // closed by the cleanup
			}
			msg := buf[:n]
			end := 12
			for end < n && msg[end] != 0 {
				end += int(msg[end]) + 1
			}
			if end+5 > n {
				continue
			}
			end += 5 // the root label, the type and the class
			resp := append([]byte(nil), msg[:end]...)
			resp[2], resp[3] = 0x81, 0x80 // response, recursion desired and available, no error
			for i := 6; i < 12; i++ {
				resp[i] = 0
			}
			if binary.BigEndian.Uint16(msg[end-4:]) == 1 { // type A
				ip := []byte{127, 0, 0, 3}
				if asked.Add(1) == 1 {
					ip[3] = 2
				}
				resp[7] = 1
				resp = append(resp, 0xC0, 0x0C, 0, 1, 0, 1, 0, 0, 0, 0, 0, 4)
				resp = append(resp, ip...)
			}
			_, _ = pc.WriteTo(resp, from) // a lost answer only fails the test that asked
		}
	}()
	old := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp", pc.LocalAddr().String())
	}}
	t.Cleanup(func() { net.DefaultResolver = old; pc.Close() }) //nolint:errcheck // test socket
}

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
	flipDNS(t)
	first, second := &pinHost{}, &pinHost{}
	l1, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l1.Addr().(*net.TCPAddr).Port
	l2, err := net.Listen("tcp", "127.0.0.3:"+strconv.Itoa(port))
	if err != nil {
		t.Fatalf("127.0.0.3:%d is not free: %v", port, err)
	}
	for l, h := range map[net.Listener]*pinHost{l1: first, l2: second} {
		s := httptest.NewUnstartedServer(h)
		s.Listener.Close() //nolint:errcheck // replaced just below
		s.Listener = l
		s.Start()
		t.Cleanup(s.Close)
	}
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

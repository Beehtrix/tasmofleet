package tasmota

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/simulator"
	"github.com/hellwand/tasmofleet/internal/testutil/flipdns"
)

type hostLog struct {
	mu       sync.Mutex
	cmnds    []string
	referers []string
}

func (h *hostLog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.cmnds = append(h.cmnds, r.URL.Query().Get("cmnd"))
	h.referers = append(h.referers, r.Referer())
	h.mu.Unlock()
	_, _ = w.Write([]byte(`{"Command":"Done"}`))
}

func (h *hostLog) seen() (cmnds, referers []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.cmnds...), append([]string(nil), h.referers...)
}

// Why (#1461): a write is a MAC check and the write itself, two requests. When the name of a device stored by hostname
// resolves again for each of them, a DNS answer that changes in between sends the write, with the stored web login,
// to another host than the one that proved it is the device. Under WithResolveOnce the first answer is used for the
// whole operation: the check, the write and the Referer all name the host the check reached.
func TestResolveOnceSendsTheCheckAndTheWriteToTheSameHost(t *testing.T) {
	flipdns.Start(t)
	first, second := &hostLog{}, &hostLog{}
	port := flipdns.Pair(t, first, second)
	cl := newClient(Options{})
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: port})
	ctx, cancel := context.WithTimeout(WithResolveOnce(context.Background()), 20*time.Second)
	defer cancel()
	for _, c := range []string{"Status 5", "MqttPassword secret"} {
		if _, err := cl.Command(ctx, tg, c); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	got, referers := first.seen()
	if len(got) != 2 || got[0] != "Status 5" || got[1] != "MqttPassword secret" {
		t.Errorf("the host the name resolved to first got %q, want the check and the write", got)
	}
	if other, _ := second.seen(); len(other) != 0 {
		t.Errorf("the host the name resolved to afterwards got %q: the write left the host that was checked", other)
	}
	for _, r := range referers {
		if r != "http://127.0.0.2/" {
			t.Errorf("Referer %q, want the IP of the pinned host", r)
		}
	}
}

// Why (#1461): the pin is for one operation. A call without WithResolveOnce (a read, the health poll) resolves the
// name as before, so a device that moved to another IP is found by its name again at the next operation.
func TestWithoutResolveOnceEveryRequestResolvesTheName(t *testing.T) {
	asked := flipdns.Start(t)
	port := flipdns.Pair(t, &hostLog{}, &hostLog{})
	cl := newClient(Options{})
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: port})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := cl.Command(ctx, tg, "Status 5"); err != nil {
		t.Fatal(err)
	}
	before := asked.Load()
	if _, err := cl.Command(ctx, tg, "Status 5"); err != nil {
		t.Fatal(err)
	}
	if asked.Load() == before {
		t.Error("the second request did not resolve the name again")
	}
}

// Why (#1461): once the check has resolved the name, the write must not resolve it a second time when the first
// lookup failed (the check then failed too, but a success after a failure must not become the pin of a later request
// of the same operation by way of a dial by name). A name that cannot be resolved is refused before any connection.
func TestResolveOnceFailsAClosedLookupInsteadOfDialingByName(t *testing.T) {
	flipdns.Start(t) // would answer a dial by name
	first, second := &hostLog{}, &hostLog{}
	port := flipdns.Pair(t, first, second)
	c := newClient(Options{}).(*httpClient)
	c.lookup = func(context.Context, string, string) ([]netip.Addr, error) { return nil, errors.New("lookup refused") }
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: port})
	ctx, cancel := context.WithTimeout(WithResolveOnce(context.Background()), 20*time.Second)
	defer cancel()
	_, err := c.Command(ctx, tg, "MqttPassword secret")
	if err == nil || !NotSent(err) {
		t.Fatalf("err = %v, want a dial failure that sent nothing", err)
	}
	a, _ := first.seen()
	b, _ := second.seen()
	if len(a)+len(b) != 0 {
		t.Errorf("a host got %q %q although the name was not resolved", a, b)
	}
}

// Why (#1461): the operation keeps the answer of the first lookup, IPv4 addresses first as the Referer wants them, and
// a lookup that failed or came back empty is not remembered, so the next request of the operation asks again. Once a
// connection was made the operation has that one address.
func TestResolveOnceKeepsTheFirstAnswerIPv4FirstAndForgetsAFailedLookup(t *testing.T) {
	answers := [][]netip.Addr{
		nil, // empty
		{netip.MustParseAddr("::1"), netip.MustParseAddr("::ffff:127.0.0.4"), netip.MustParseAddr("127.0.0.5")},
	}
	var calls int
	lookup := func(context.Context, string, string) ([]netip.Addr, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("down")
		}
		a := answers[0]
		answers = answers[1:]
		return a, nil
	}
	ro := &resolveOnce{ips: map[string][]netip.Addr{}, up: map[string]netip.Addr{}}
	for i := 0; i < 2; i++ { // a failure, then an empty answer: nothing is remembered
		if ips, err := ro.resolve(t.Context(), lookup, "plug.pin.test"); err == nil {
			t.Fatalf("resolved to %v on a failed lookup", ips)
		}
	}
	want := []netip.Addr{netip.MustParseAddr("127.0.0.4"), netip.MustParseAddr("127.0.0.5"), netip.MustParseAddr("::1")}
	ips, err := ro.resolve(t.Context(), lookup, "plug.pin.test")
	if err != nil || !slices.Equal(ips, want) {
		t.Fatalf("answer %v, %v; want %v (IPv4 first, unmapped)", ips, err, want)
	}
	if again, _ := ro.resolve(t.Context(), lookup, "plug.pin.test"); !slices.Equal(again, want) || calls != 3 {
		t.Errorf("second resolve %v after %d lookups, want the same answer and no new lookup", again, calls)
	}
	ro.connected("plug.pin.test", want[1])
	if up, _ := ro.resolve(t.Context(), lookup, "plug.pin.test"); !slices.Equal(up, want[1:2]) {
		t.Errorf("after a connection the operation has %v, want only %v", up, want[1])
	}
}

// Why (#1461): pinning must not make a name with several addresses less reachable than the dialer made it. The first
// address refuses the connection, the second is the device: the check goes to the second and the write follows it
// there, the third address (another host) gets nothing.
func TestResolveOnceTriesTheNextAddressWhenTheFirstRefuses(t *testing.T) {
	device, other := &hostLog{}, &hostLog{}
	port := flipdns.Pair(t, device, other)
	c := newClient(Options{}).(*httpClient)
	c.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		// 127.0.0.9 has no listener: the connection is refused at once.
		return []netip.Addr{netip.MustParseAddr("127.0.0.9"), netip.MustParseAddr("127.0.0.2"), netip.MustParseAddr("127.0.0.3")}, nil
	}
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: port})
	ctx, cancel := context.WithTimeout(WithResolveOnce(context.Background()), 20*time.Second)
	defer cancel()
	for _, cmnd := range []string{"Status 5", "MqttPassword secret"} {
		if _, err := c.Command(ctx, tg, cmnd); err != nil {
			t.Fatalf("%s: %v", cmnd, err)
		}
	}
	if got, _ := device.seen(); len(got) != 2 {
		t.Errorf("the address that connected got %q, want the check and the write", got)
	}
	if got, _ := other.seen(); len(got) != 0 {
		t.Errorf("the next address of the answer got %q", got)
	}
}

// Why (#1461): the Referer names the pinned IPv4 address, not a second lookup; a name pinned to an IPv6 address
// keeps the stored name there, as an unresolvable name did before.
func TestResolveOnceRefererFollowsThePin(t *testing.T) {
	c := newClient(Options{}).(*httpClient)
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: 80})
	for _, tc := range []struct{ ip, want string }{{"127.0.0.2", "http://127.0.0.2/"}, {"::1", "http://plug.pin.test/"}} {
		c.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr(tc.ip)}, nil
		}
		req, err := http.NewRequestWithContext(WithResolveOnce(t.Context()), http.MethodGet, "http://plug.pin.test/", nil)
		if err != nil {
			t.Fatal(err)
		}
		c.setReferer(req, tg)
		if got := req.Header.Get("Referer"); got != tc.want {
			t.Errorf("pin %s: Referer %q, want %q", tc.ip, got, tc.want)
		}
	}
}

// Why (#1461): a device stored by IP has nothing to resolve; the operation must still reach it.
func TestResolveOnceReachesADeviceStoredByIP(t *testing.T) {
	_, sim := uploadSim(t, simulator.DeviceSpec{})
	ctx, cancel := context.WithTimeout(WithResolveOnce(context.Background()), 20*time.Second)
	defer cancel()
	if _, err := newClient(Options{}).Command(ctx, sim, "Status 2"); err != nil {
		t.Fatalf("Command: %v", err)
	}
}

// Why (#1461): when no address of the answer takes the connection, nothing was sent, so the router may fail over to
// MQTT, and the dial fails as it does without the mark.
func TestResolveOnceWithNoReachableAddressSendsNothing(t *testing.T) {
	c := newClient(Options{}).(*httpClient)
	c.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.9"), netip.MustParseAddr("127.0.0.8")}, nil // no listener
	}
	tg := TargetFor(model.Device{ID: 7, Address: "plug.pin.test", Port: 9})
	ctx, cancel := context.WithTimeout(WithResolveOnce(context.Background()), 20*time.Second)
	defer cancel()
	_, err := c.Command(ctx, tg, "MqttPassword secret")
	if err == nil || !NotSent(err) {
		t.Fatalf("err = %v, want a dial failure that sent nothing", err)
	}
}

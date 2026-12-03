// Package flipdns is a DNS answer that changes (tests only): the process's resolver is a server on loopback that
// answers the first A query for any name 127.0.0.2 and every later one 127.0.0.3, and Pair starts one host behind
// each address. A request that resolves the name twice reaches two hosts (#1461). Nothing leaves the machine; a test
// that uses it must not run in parallel, since it replaces net.DefaultResolver.
package flipdns

import (
	"context"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
)

// Start makes the flipping server the resolver until the test ends and returns the number of A queries it has had.
// A client built before the call keeps the resolver it was built with.
func Start(t testing.TB) *atomic.Int32 {
	t.Helper()
	pc, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32
	go func() {
		buf := make([]byte, 512)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return // closed by the cleanup
			}
			if resp := answer(buf[:n], &asked); resp != nil {
				_, _ = pc.WriteTo(resp, from) // a lost answer only fails the test that asked
			}
		}
	}()
	old := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp", pc.LocalAddr().String())
	}}
	t.Cleanup(func() { net.DefaultResolver = old; pc.Close() }) //nolint:errcheck // test socket
	return &asked
}

// answer is the response to the query msg: an A record for an A question, an empty answer for any other.
func answer(msg []byte, asked *atomic.Int32) []byte {
	end := 12
	for end < len(msg) && msg[end] != 0 {
		end += int(msg[end]) + 1
	}
	if end+5 > len(msg) {
		return nil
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
	return resp
}

// Pair serves first on 127.0.0.2 and second on 127.0.0.3, both on the returned port, until the test ends.
func Pair(t testing.TB, first, second http.Handler) (port int) {
	t.Helper()
	l1, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatal(err)
	}
	port = l1.Addr().(*net.TCPAddr).Port
	l2, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.3:"+strconv.Itoa(port))
	if err != nil {
		t.Fatalf("127.0.0.3:%d is not free: %v", port, err)
	}
	for l, h := range map[net.Listener]http.Handler{l1: first, l2: second} {
		s := httptest.NewUnstartedServer(h)
		s.Listener.Close() //nolint:errcheck // replaced just below
		s.Listener = l
		s.Start()
		t.Cleanup(s.Close)
	}
	return port
}

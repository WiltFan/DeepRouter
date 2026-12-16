package gateway

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func clearProxyEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		old, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, old)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
}

func TestDoHFallbackDialsResolvedIP(t *testing.T) {
	clearProxyEnvironment(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			accepted <- conn
		}
	}()

	oldResolver := resolveHostDoH
	resolveHostDoH = func(_ context.Context, host string) ([]net.IP, error) {
		if host != "gateway.invalid" {
			t.Errorf("resolved host %q", host)
		}
		return []net.IP{net.ParseIP("127.0.0.1")}, nil
	}
	t.Cleanup(func() { resolveHostDoH = oldResolver })

	dialed := ""
	dial := withDoHFallback(func(_ context.Context, network, address string) (net.Conn, error) {
		dialed = address
		if strings.HasPrefix(address, "gateway.invalid:") {
			return nil, &net.DNSError{Err: "no such host", Name: "gateway.invalid"}
		}
		return (&net.Dialer{}).Dial(network, address)
	})
	conn, err := dial(context.Background(), "tcp", "gateway.invalid:"+strings.Split(listener.Addr().String(), ":")[1])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if !strings.HasPrefix(dialed, "127.0.0.1:") {
		t.Fatalf("dialed %q", dialed)
	}
	select {
	case serverConn := <-accepted:
		_ = serverConn.Close()
	case <-time.After(time.Second):
		t.Fatal("listener did not accept fallback connection")
	}
}

func TestDoHFallbackSkipsProxyAndNonDNSErrors(t *testing.T) {
	oldResolver := resolveHostDoH
	resolveHostDoH = func(context.Context, string) ([]net.IP, error) {
		t.Fatal("DoH resolver called unexpectedly")
		return nil, nil
	}
	t.Cleanup(func() { resolveHostDoH = oldResolver })

	t.Run("proxy", func(t *testing.T) {
		t.Setenv("HTTPS_PROXY", "http://proxy.invalid:8080")
		originalErr := &net.DNSError{Err: "no such host", Name: "gateway.invalid"}
		dial := withDoHFallback(func(context.Context, string, string) (net.Conn, error) { return nil, originalErr })
		_, err := dial(context.Background(), "tcp", "gateway.invalid:443")
		if err != originalErr {
			t.Fatalf("got %v, want original DNS error", err)
		}
	})
	t.Run("non-dns", func(t *testing.T) {
		clearProxyEnvironment(t)
		originalErr := errors.New("connection refused")
		dial := withDoHFallback(func(context.Context, string, string) (net.Conn, error) { return nil, originalErr })
		_, err := dial(context.Background(), "tcp", "gateway.invalid:443")
		if err != originalErr {
			t.Fatalf("got %v, want original error", err)
		}
	})
}

func TestDoHFallbackSkipsIPLiteral(t *testing.T) {
	clearProxyEnvironment(t)
	oldResolver := resolveHostDoH
	resolveHostDoH = func(context.Context, string) ([]net.IP, error) {
		t.Fatal("DoH resolver called for IP literal")
		return nil, nil
	}
	t.Cleanup(func() { resolveHostDoH = oldResolver })
	originalErr := &net.DNSError{Err: "no such host", Name: "127.0.0.1"}
	dial := withDoHFallback(func(context.Context, string, string) (net.Conn, error) { return nil, originalErr })
	_, err := dial(context.Background(), "tcp", "127.0.0.1:443")
	if err != originalErr {
		t.Fatalf("got %v, want original error", err)
	}
}

func TestQueryDoHFiltersAnswersAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/dns-json" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		if r.URL.Query().Get("type") == "1" {
			_, _ = w.Write([]byte(`{"Status":0,"Answer":[{"type":5,"data":"alias.example."},{"type":28,"data":"2001:db8::1"},{"type":1,"data":"192.0.2.1"},{"type":1,"data":"not-an-ip"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"Status":3,"Answer":[{"type":28,"data":"2001:db8::1"}]}`))
	}))
	defer srv.Close()
	client := srv.Client()
	ips, err := queryDoH(context.Background(), client, srv.URL, "example.test", 1)
	if err != nil || len(ips) != 1 || !ips[0].Equal(net.ParseIP("192.0.2.1")) {
		t.Fatalf("ips=%v err=%v", ips, err)
	}
	_, err = queryDoH(context.Background(), client, srv.URL, "example.test", 28)
	if err == nil || !strings.Contains(err.Error(), "status 3") {
		t.Fatalf("expected DNS status failure, got %v", err)
	}
}

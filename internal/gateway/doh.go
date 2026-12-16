package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var resolveHostDoH = resolveDoH

func withDoHFallback(original func(context.Context, string, string) (net.Conn, error)) func(context.Context, string, string) (net.Conn, error) {
	if original == nil {
		dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
		original = dialer.DialContext
	}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := original(ctx, network, address)
		if err == nil {
			return conn, nil
		}
		var dnsErr *net.DNSError
		host, port, splitErr := net.SplitHostPort(address)
		if !errors.As(err, &dnsErr) || splitErr != nil || net.ParseIP(host) != nil || hasProxyEnvironment() {
			return nil, err
		}
		ips, dohErr := resolveHostDoH(ctx, host)
		if dohErr != nil {
			return nil, err
		}
		for _, ip := range ips {
			conn, dialErr := original(ctx, network, net.JoinHostPort(ip.String(), port))
			if dialErr == nil {
				return conn, nil
			}
		}
		return nil, err
	}
}

func hasProxyEnvironment() bool {
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return true
		}
	}
	return false
}

type dohResponse struct {
	Status int `json:"Status"`
	Answer []struct {
		Type int    `json:"type"`
		Data string `json:"data"`
	} `json:"Answer"`
}

func resolveDoH(ctx context.Context, host string) ([]net.IP, error) {
	endpoints := []string{
		"https://223.5.5.5/resolve",
		"https://1.12.12.12/dns-query",
	}
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	for _, endpoint := range endpoints {
		ips, err := queryDoH(ctx, client, endpoint, host, 1)
		if err == nil && len(ips) > 0 {
			return ips, nil
		}
		ips, err = queryDoH(ctx, client, endpoint, host, 28)
		if err == nil && len(ips) > 0 {
			return ips, nil
		}
	}
	return nil, fmt.Errorf("DoH lookup failed for %s", host)
}

func queryDoH(ctx context.Context, client *http.Client, endpoint, host string, recordType int) ([]net.IP, error) {
	query, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	values := query.Query()
	values.Set("name", host)
	values.Set("type", fmt.Sprint(recordType))
	query.RawQuery = values.Encode()
	reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, query.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("DoH HTTP status %d", resp.StatusCode)
	}
	var payload dohResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Status != 0 {
		return nil, fmt.Errorf("DoH DNS status %d", payload.Status)
	}
	var ips []net.IP
	for _, answer := range payload.Answer {
		if answer.Type != recordType {
			continue
		}
		ip := net.ParseIP(answer.Data)
		if ip == nil || (recordType == 1 && ip.To4() == nil) || (recordType == 28 && ip.To4() != nil) {
			continue
		}
		ips = append(ips, ip)
	}
	return ips, nil
}

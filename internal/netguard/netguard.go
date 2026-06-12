package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const MaxRedirects = 5

func NewHTTPClient(timeout time.Duration) *http.Client {
	return NewHTTPClientWithOptions(timeout, false)
}

func NewHTTPClientWithOptions(timeout time.Duration, allowPrivateTargets bool) *http.Client {
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network string, address string) (net.Conn, error) {
			return dialContext(ctx, network, address, allowPrivateTargets)
		},
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= MaxRedirects {
				return errors.New("stopped after too many redirects")
			}
			if allowPrivateTargets {
				return nil
			}
			return ValidateURL(req.URL)
		},
	}
}

func ValidateHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	return ValidateURL(u)
}

func ValidateURL(u *url.URL) error {
	if u == nil {
		return errors.New("url is required")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return errors.New("url host is required")
	}
	ips, err := resolveHost(context.Background(), host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if !isAllowedIP(ip) {
			return fmt.Errorf("url resolves to disallowed address %s", ip.String())
		}
	}
	return nil
}

func safeDialContext(ctx context.Context, network string, address string) (net.Conn, error) {
	return dialContext(ctx, network, address, false)
}

func dialContext(ctx context.Context, network string, address string, allowPrivateTargets bool) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if allowPrivateTargets {
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(host, port))
	}
	ips, err := resolveHost(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if !isAllowedIP(ip) {
			return nil, fmt.Errorf("refusing to dial disallowed address %s", ip.String())
		}
	}
	var firstErr error
	dialer := &net.Dialer{}
	for _, ip := range ips {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return nil, errors.New("host did not resolve to an address")
}

func resolveHost(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve host %q: %w", host, err)
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		ips = append(ips, addr.IP)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("host %q did not resolve to an address", host)
	}
	return ips, nil
}

func isAllowedIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		return !isIPv4Blocked(ip4)
	}
	return !isIPv6Blocked(ip)
}

func isIPv4Blocked(ip net.IP) bool {
	privateBlocks := []string{
		"0.0.0.0/8",
		"100.64.0.0/10",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"172.16.0.0/12",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"192.168.0.0/16",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"224.0.0.0/4",
		"240.0.0.0/4",
	}
	for _, cidr := range privateBlocks {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

func isIPv6Blocked(ip net.IP) bool {
	blocked := []string{
		"::/128",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
		"ff00::/8",
		"2001:db8::/32",
	}
	for _, cidr := range blocked {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

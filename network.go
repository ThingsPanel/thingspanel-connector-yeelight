package main

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

func safeEndpoint(raw string, schemes ...string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("invalid endpoint: use scheme://host[:port]")
	}
	for _, s := range schemes {
		if u.Scheme == s {
			return u, nil
		}
	}
	return nil, errors.New("unsupported endpoint scheme")
}
func allowDial(ctx context.Context, network, address string) (net.Conn, error) {
	env := strings.ToUpper(strings.ReplaceAll(connectorID, "-", "_")) + "_ALLOWED_CIDRS"
	raw := os.Getenv(env)
	if raw == "" {
		if os.Getenv("THINGSPANEL_BACKEND_URL") != "" {
			return nil, errors.New("operator CIDR allowlist required")
		}
		raw = "127.0.0.0/8,::1/128"
	}
	var nets []*net.IPNet
	for _, s := range strings.Split(raw, ",") {
		_, n, e := net.ParseCIDR(strings.TrimSpace(s))
		if e != nil {
			return nil, errors.New("invalid CIDR allowlist")
		}
		bits, _ := n.Mask.Size()
		if bits == 0 {
			return nil, errors.New("unrestricted CIDR forbidden")
		}
		nets = append(nets, n)
	}
	host, port, e := net.SplitHostPort(address)
	if e != nil {
		return nil, e
	}
	ips, e := net.DefaultResolver.LookupIPAddr(ctx, host)
	if e != nil || len(ips) == 0 {
		return nil, errors.New("endpoint resolution failed")
	}
	for _, v := range ips {
		ip := v.IP
		ok := false
		for _, n := range nets {
			if n.Contains(ip) {
				ok = true
			}
		}
		if !ok || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
			return nil, errors.New("endpoint outside authorized network")
		}
	}
	return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

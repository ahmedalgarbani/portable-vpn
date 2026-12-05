package proxy

import (
	"context"
	"net"
	"net/netip"
	"time"
)

// Direct is a Backend that connects without the VPN. The VS Code extension
// uses it while the user has switched the VPN off (and the kill switch is
// off), so programs that were pointed at the proxy keep working.
type Direct struct{}

var directDialer = &net.Dialer{KeepAlive: 30 * time.Second}

// DialContext connects directly.
func (Direct) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return directDialer.DialContext(ctx, network, address)
}

// LookupHost resolves with the system resolver.
func (Direct) LookupHost(ctx context.Context, host string) ([]netip.Addr, error) {
	if a, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{a}, nil
	}
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	for i := range addrs {
		addrs[i] = addrs[i].Unmap()
	}
	return addrs, err
}

// ListenUDP opens a normal UDP socket for SOCKS5 UDP ASSOCIATE.
func (Direct) ListenUDP(ipv6 bool) (net.PacketConn, error) {
	if ipv6 {
		c, err := net.ListenUDP("udp6", nil)
		if err != nil {
			return nil, nil // no IPv6 on this machine
		}
		return c, nil
	}
	c, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil, err // never a typed nil inside the interface
	}
	return c, nil
}

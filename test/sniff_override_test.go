package main

import (
	"context"
	"crypto/tls"
	"net"
	"net/netip"
	"strconv"
	"testing"
	"time"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/json/badjson"
	"github.com/sagernet/sing/common/json/badoption"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/protocol/socks"

	"github.com/stretchr/testify/require"
)

// startTLSServer listens on listenAddress:testPort with the given certificate
// and replies with a fixed payload after a successful handshake.
func startTLSServer(t *testing.T, listenAddress string, certPath string, keyPath string) {
	certificate, err := tls.LoadX509KeyPair(certPath, keyPath)
	require.NoError(t, err)
	listener, err := tls.Listen("tcp", net.JoinHostPort(listenAddress, strconv.Itoa(int(testPort))), &tls.Config{
		Certificates: []tls.Certificate{certificate},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		listener.Close()
	})
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				_, _ = conn.Write([]byte("pong"))
				conn.Close()
			}()
		}
	}()
}

// dialMixedAndReadPong dials destination:testPort through the mixed inbound via
// SOCKS5, performs a TLS handshake with the given SNI and asserts the fixed
// payload from startTLSServer is received.
func dialMixedAndReadPong(t *testing.T, destination string, serverName string) {
	t.Helper()
	dialer := socks.NewClient(N.SystemDialer, M.ParseSocksaddrHostPort("127.0.0.1", clientPort), socks.Version5, "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	rawConn, err := dialer.DialContext(ctx, "tcp", M.ParseSocksaddrHostPort(destination, testPort))
	require.NoError(t, err)
	defer rawConn.Close()

	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName:         serverName,
		InsecureSkipVerify: true,
	})
	require.NoError(t, tlsConn.HandshakeContext(ctx))

	response := make([]byte, 4)
	tlsConn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := tlsConn.Read(response)
	require.NoError(t, err)
	require.Equal(t, "pong", string(response[:n]))
}

// TestSniffOverrideDestination covers the fork-only action.sniff.override_destination
// field: the sniffed SNI replaces the destination before the following rules match.
//
// Client dials the literal address 127.0.0.1:testPort, but sends SNI "localhost".
// With override_destination enabled the destination becomes localhost:testPort and
// the trailing ip_cidr rule no longer matches, so the connection reaches the TLS
// server. Without it the destination stays 127.0.0.1 and the reject rule closes it.
func TestSniffOverrideDestination(t *testing.T) {
	_, certPath, keyPath := createSelfSignedCertificate(t, "localhost")
	startTLSServer(t, "127.0.0.1", certPath, keyPath)

	startInstance(t, option.Options{
		Inbounds: []option.Inbound{
			{
				Type: C.TypeMixed,
				Tag:  "mixed-in",
				Options: &option.HTTPMixedInboundOptions{
					ListenOptions: option.ListenOptions{
						Listen:     common.Ptr(badoption.Addr(netip.IPv4Unspecified())),
						ListenPort: clientPort,
					},
				},
			},
		},
		Outbounds: []option.Outbound{
			{
				Type: C.TypeDirect,
			},
		},
		Route: &option.RouteOptions{
			Rules: []option.Rule{
				{
					Type: C.RuleTypeDefault,
					DefaultOptions: option.DefaultRule{
						RuleAction: option.RuleAction{
							Action: C.RuleActionTypeSniff,
							SniffOptions: option.RouteActionSniff{
								Sniffer:             []string{C.ProtocolTLS},
								OverrideDestination: true,
							},
						},
					},
				},
				{
					Type: C.RuleTypeDefault,
					DefaultOptions: option.DefaultRule{
						RawDefaultRule: option.RawDefaultRule{
							IPCIDR: []*badoption.Prefixable{new(badoption.Prefixable(netip.MustParsePrefix("127.0.0.1/32")))},
						},
						RuleAction: option.RuleAction{
							Action: C.RuleActionTypeReject,
							// Programmatic option.Options construction bypasses
							// RejectActionOptions.UnmarshalJSON, which normally fills
							// this default in.
							RejectOptions: option.RejectActionOptions{
								Method: C.RuleActionRejectMethodDefault,
							},
						},
					},
				},
			},
		},
	})

	dialMixedAndReadPong(t, "127.0.0.1", "localhost")
}

// sniffOverrideAfterResolveHosts maps the connection's original domain to the
// stale address 192.0.2.1 (nothing listens there) and the sniffed SNI domain to
// the local TLS server.
func sniffOverrideAfterResolveHosts() *badjson.TypedMap[string, badoption.Listable[netip.Addr]] {
	var predefined badjson.TypedMap[string, badoption.Listable[netip.Addr]]
	predefined.Put("initial.test", []netip.Addr{netip.MustParseAddr("192.0.2.1")})
	predefined.Put("sniffed.test", []netip.Addr{netip.MustParseAddr("127.0.0.1")})
	return &predefined
}

// sniffOverrideAfterResolveOptions builds an instance whose first rule resolves
// initial.test through the hosts DNS server (filling DestinationAddresses) and
// whose second rule sniffs the TLS SNI sniffed.test with override_destination.
func sniffOverrideAfterResolveOptions(trailingRules []option.Rule, outbound option.Outbound) option.Options {
	rules := []option.Rule{
		{
			Type: C.RuleTypeDefault,
			DefaultOptions: option.DefaultRule{
				RuleAction: option.RuleAction{
					Action:         C.RuleActionTypeResolve,
					ResolveOptions: option.RouteActionResolve{Server: "test-hosts"},
				},
			},
		},
		{
			Type: C.RuleTypeDefault,
			DefaultOptions: option.DefaultRule{
				RuleAction: option.RuleAction{
					Action: C.RuleActionTypeSniff,
					SniffOptions: option.RouteActionSniff{
						Sniffer:             []string{C.ProtocolTLS},
						OverrideDestination: true,
					},
				},
			},
		},
	}
	rules = append(rules, trailingRules...)
	return option.Options{
		DNS: &option.DNSOptions{
			RawDNSOptions: option.RawDNSOptions{
				Servers: []option.DNSServerOptions{
					{
						Type:    C.DNSTypeHosts,
						Tag:     "test-hosts",
						Options: &option.HostsDNSServerOptions{Predefined: sniffOverrideAfterResolveHosts()},
					},
				},
			},
		},
		Inbounds: []option.Inbound{
			{
				Type: C.TypeMixed,
				Tag:  "mixed-in",
				Options: &option.HTTPMixedInboundOptions{
					ListenOptions: option.ListenOptions{
						Listen:     common.Ptr(badoption.Addr(netip.IPv4Unspecified())),
						ListenPort: clientPort,
					},
				},
			},
		},
		Outbounds: []option.Outbound{outbound},
		Route: &option.RouteOptions{
			DefaultDomainResolver: &option.DomainResolveOptions{Server: "test-hosts"},
			Rules:                 rules,
		},
	}
}

// TestSniffOverrideDestinationAfterResolve covers the stale-address bug on the
// rule-matching path: a preceding resolve action fills DestinationAddresses with
// 192.0.2.1. After the sniff override the destination is the domain sniffed.test,
// so the ip_cidr 192.0.2.1/32 rule must no longer match; if the address list were
// kept, the reject rule would close the connection before the TLS handshake.
func TestSniffOverrideDestinationAfterResolve(t *testing.T) {
	_, certPath, keyPath := createSelfSignedCertificate(t, "sniffed.test")
	startTLSServer(t, "127.0.0.1", certPath, keyPath)

	options := sniffOverrideAfterResolveOptions([]option.Rule{
		{
			Type: C.RuleTypeDefault,
			DefaultOptions: option.DefaultRule{
				RawDefaultRule: option.RawDefaultRule{
					IPCIDR: []*badoption.Prefixable{new(badoption.Prefixable(netip.MustParsePrefix("192.0.2.1/32")))},
				},
				RuleAction: option.RuleAction{
					Action: C.RuleActionTypeReject,
					RejectOptions: option.RejectActionOptions{
						Method: C.RuleActionRejectMethodDefault,
					},
				},
			},
		},
	}, option.Outbound{Type: C.TypeDirect})
	startInstance(t, options)

	// Dial the resolved domain, but send the sniffed SNI.
	dialMixedAndReadPong(t, "initial.test", "sniffed.test")
}

// TestSniffOverrideDestinationAfterResolveDial covers the stale-address bug on
// the dial path: without any ip_cidr rule, the direct outbound must dial the
// sniffed domain sniffed.test (127.0.0.1) instead of the stale resolved address
// 192.0.2.1 stored in DestinationAddresses.
func TestSniffOverrideDestinationAfterResolveDial(t *testing.T) {
	_, certPath, keyPath := createSelfSignedCertificate(t, "sniffed.test")
	startTLSServer(t, "127.0.0.1", certPath, keyPath)

	options := sniffOverrideAfterResolveOptions(nil, option.Outbound{
		Type: C.TypeDirect,
		Options: &option.DirectOutboundOptions{
			DialerOptions: option.DialerOptions{
				AbstractDialerOptions: option.AbstractDialerOptions{
					ConnectTimeout: badoption.Duration(2 * time.Second),
				},
			},
		},
	})
	startInstance(t, options)

	dialMixedAndReadPong(t, "initial.test", "sniffed.test")
}

package main

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

type config struct {
	addresses, routes    []netip.Prefix
	mtu                  int
	host, port, settings string
	dns                  []netip.Addr
}

func parse(data string) (c config, err error) {
	c.mtu = 1280
	section := ""
	f := map[string]string{}
	for i, l := range strings.Split(strings.TrimPrefix(data, "\ufeff"), "\n") {
		l = strings.TrimSpace(strings.SplitN(l, "#", 2)[0])
		if l == "" {
			continue
		}
		bad := fmt.Errorf("Check profile line %d", i+1)
		if l == "[Interface]" && section == "" {
			section = "i"
			continue
		}
		if l == "[Peer]" && section == "i" {
			section = "p"
			continue
		}
		if l == "[Peer]" {
			return c, errors.New("Only one peer is supported")
		}
		k, v, ok := strings.Cut(l, "=")
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if !ok || v == "" || section == "" {
			return c, bad
		}
		if f[k] != "" && k != "address" && k != "allowedips" && k != "dns" {
			return c, bad
		}
		f[k] = v
		switch section + k {
		case "iprivatekey", "ppublickey", "ppresharedkey":
			b, e := base64.StdEncoding.DecodeString(v)
			if e != nil || len(b) != 32 || string(b) == string(make([]byte, 32)) {
				return c, bad
			}
			f[k] = hex.EncodeToString(b)
		case "iaddress", "pallowedips":
			for _, a := range strings.Split(v, ",") {
				a = strings.TrimSpace(a)
				if ip, e := netip.ParseAddr(a); e == nil {
					a += "/" + strconv.Itoa(ip.BitLen())
				}
				p, e := netip.ParsePrefix(a)
				if e != nil || p.Addr().Is4In6() {
					return c, bad
				}
				if k == "address" {
					if p.Addr().IsUnspecified() || p.Addr().IsLoopback() || p.Addr().IsMulticast() {
						return c, bad
					}
					c.addresses = append(c.addresses, p)
				} else {
					c.routes = append(c.routes, p.Masked())
				}
			}
		case "pendpoint":
			h, p, e := net.SplitHostPort(v)
			if e != nil || h == "" {
				return c, bad
			}
			n, e := strconv.ParseUint(p, 10, 16)
			if e != nil || n == 0 {
				return c, bad
			}
			c.host = h
			c.port = strconv.Itoa(int(n))
		case "imtu":
			n, e := strconv.Atoi(v)
			if e != nil || n < 576 || n > 1500 {
				return c, bad
			}
			c.mtu = n
		case "idns":
			for _, value := range strings.Split(v, ",") {
				ip, e := netip.ParseAddr(strings.TrimSpace(value))
				if e != nil || !ip.IsGlobalUnicast() || ip.Zone() != "" || ip.Is4In6() || len(c.dns) >= 3 {
					return c, errors.New("DNS requires 1 to 3 server IP addresses")
				}
				c.dns = append(c.dns, ip)
			}
		case "ilistenport", "ppersistentkeepalive":
			n, e := strconv.ParseUint(v, 10, 16)
			if e != nil {
				return c, bad
			}
			f[k] = strconv.Itoa(int(n))
		default:
			return c, bad
		}
	}
	if len(c.addresses) == 0 || len(c.routes) == 0 || c.host == "" || f["privatekey"] == "" || f["publickey"] == "" {
		return c, errors.New("Missing address, keys, endpoint or AllowedIPs")
	}
	if len(c.addresses) > 8 || len(c.routes) > 128 {
		return c, errors.New("Too many addresses or routes")
	}
	for _, pair := range [][2]string{{"privatekey", "private_key"}, {"listenport", "listen_port"}, {"publickey", "public_key"}, {"presharedkey", "preshared_key"}, {"persistentkeepalive", "persistent_keepalive_interval"}} {
		if v := f[pair[0]]; v != "" {
			c.settings += pair[1] + "=" + v + "\n"
		}
	}
	for _, p := range c.routes {
		c.settings += "allowed_ip=" + p.String() + "\n"
	}
	for _, srv := range c.dns {
		covered, matching := false, false
		for _, p := range c.routes {
			covered = covered || p.Contains(srv)
		}
		for _, p := range c.addresses {
			matching = matching || p.Addr().BitLen() == srv.BitLen()
		}
		if !covered {
			return c, fmt.Errorf("Add %s/%d to AllowedIPs for DNS", srv, srv.BitLen())
		}
		if !matching {
			return c, errors.New("DNS requires a matching tunnel address family")
		}
	}
	return c, nil
}

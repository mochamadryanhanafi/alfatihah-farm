// Package clientip menentukan alamat IP klien yang sebenarnya ketika API berada di belakang
// proxy atau Cloudflare. Header penerus HANYA dipercaya bila permintaan terbukti datang dari
// sumber tepercaya; selain itu dipakai alamat koneksi langsung.
package clientip

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"strings"
)

const (
	// HeaderEdgeSecret dan HeaderEdgeClientIP dikirim oleh Worker web (BFF). Rahasianya dibagi
	// lewat AFMS_EDGE_SECRET (Worker: `wrangler secret put`). Header IP hanya dipercaya bila
	// rahasia cocok — IP Cloudflare saja tidak cukup, karena siapa pun bisa lewat Cloudflare.
	HeaderEdgeSecret   = "X-Afms-Edge-Secret"
	HeaderEdgeClientIP = "X-Afms-Client-Ip"
)

// Resolver membaca IP klien. Nilai nol aman: selalu memakai alamat koneksi.
type Resolver struct {
	trusted    []*net.IPNet
	edgeSecret string
}

// New membuat Resolver. trustedCIDRs: proxy yang boleh menyetel CF-Connecting-IP / X-Forwarded-For
// (mis. rentang Cloudflare atau 127.0.0.1/32 untuk nginx lokal). edgeSecret kosong = jalur Worker nonaktif.
func New(trustedCIDRs []string, edgeSecret string) (*Resolver, error) {
	r := &Resolver{edgeSecret: edgeSecret}
	for _, c := range trustedCIDRs {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if !strings.Contains(c, "/") { // alamat tunggal
			if ip := net.ParseIP(c); ip != nil {
				if ip.To4() != nil {
					c += "/32"
				} else {
					c += "/128"
				}
			}
		}
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			return nil, fmt.Errorf("clientip: CIDR proxy tepercaya tidak valid %q: %w", c, err)
		}
		r.trusted = append(r.trusted, n)
	}
	return r, nil
}

// IP mengembalikan alamat klien. Urutan: rahasia edge (Worker) → CF-Connecting-IP / X-Forwarded-For
// bila koneksi dari proxy tepercaya → alamat koneksi.
func (r *Resolver) IP(req *http.Request) string {
	remote := remoteHost(req)
	if r == nil {
		return remote
	}
	if r.edgeSecret != "" {
		got := req.Header.Get(HeaderEdgeSecret)
		if got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(r.edgeSecret)) == 1 {
			if ip := net.ParseIP(strings.TrimSpace(req.Header.Get(HeaderEdgeClientIP))); ip != nil {
				return ip.String()
			}
		}
	}
	if !r.isTrusted(remote) {
		return remote
	}
	if ip := net.ParseIP(strings.TrimSpace(req.Header.Get("CF-Connecting-IP"))); ip != nil {
		return ip.String()
	}
	// X-Forwarded-For: telusuri dari kanan, lewati proxy tepercaya; yang pertama bukan proxy = klien.
	parts := strings.Split(strings.Join(req.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(parts) - 1; i >= 0; i-- {
		ip := net.ParseIP(strings.TrimSpace(parts[i]))
		if ip == nil {
			break
		}
		if !r.isTrusted(ip.String()) {
			return ip.String()
		}
	}
	return remote
}

func (r *Resolver) isTrusted(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, n := range r.trusted {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func remoteHost(req *http.Request) string {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return host
}

package clientip

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func req(remote string, h map[string]string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = remote
	for k, v := range h {
		r.Header.Set(k, v)
	}
	return r
}

func TestIP(t *testing.T) {
	res, err := New([]string{"173.245.48.0/20", "10.0.0.1"}, "rahasia-uji")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		r    *http.Request
		want string
	}{
		{"langsung tanpa header", req("203.0.113.9:1234", nil), "203.0.113.9"},
		{"header dipalsukan dari sumber tak tepercaya diabaikan", req("203.0.113.9:1234", map[string]string{"CF-Connecting-IP": "1.2.3.4", "X-Forwarded-For": "5.6.7.8"}), "203.0.113.9"},
		{"CF-Connecting-IP dari proxy tepercaya", req("173.245.48.5:443", map[string]string{"CF-Connecting-IP": "198.51.100.7"}), "198.51.100.7"},
		{"X-Forwarded-For dari kanan, lewati proxy tepercaya", req("10.0.0.1:80", map[string]string{"X-Forwarded-For": "9.9.9.9, 198.51.100.8, 10.0.0.1"}), "198.51.100.8"},
		{"rahasia edge benar → IP dari Worker", req("173.245.48.5:443", map[string]string{HeaderEdgeSecret: "rahasia-uji", HeaderEdgeClientIP: "198.51.100.20", "CF-Connecting-IP": "104.28.0.1"}), "198.51.100.20"},
		{"rahasia edge salah → tidak dipercaya", req("203.0.113.9:1234", map[string]string{HeaderEdgeSecret: "salah", HeaderEdgeClientIP: "198.51.100.20"}), "203.0.113.9"},
		{"IP edge tidak valid → jatuh ke koneksi", req("203.0.113.9:1234", map[string]string{HeaderEdgeSecret: "rahasia-uji", HeaderEdgeClientIP: "bukan-ip"}), "203.0.113.9"},
	}
	for _, c := range cases {
		if got := res.IP(c.r); got != c.want {
			t.Errorf("%s: dapat %q, mau %q", c.name, got, c.want)
		}
	}
}

func TestResolverNolAman(t *testing.T) {
	var res *Resolver
	if got := res.IP(req("203.0.113.9:1", map[string]string{"X-Forwarded-For": "1.1.1.1"})); got != "203.0.113.9" {
		t.Fatalf("resolver nil harus memakai alamat koneksi, dapat %q", got)
	}
	if _, err := New([]string{"bukan-cidr"}, ""); err == nil {
		t.Fatal("CIDR tak valid harus ditolak")
	}
}

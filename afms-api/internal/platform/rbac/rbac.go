// Package rbac mengevaluasi string izin "domain.action".
// Aturannya identik dengan RBAC.md §2 di spesifikasi aplikasi:
// cocok bila sama persis, atau pemegang punya "domain.*", atau "*".
package rbac

import (
	"sort"
	"strings"
)

// Set adalah kumpulan izin seorang pengguna pada satu farm.
type Set map[string]struct{}

// NewSet membuat Set dari daftar string izin.
func NewSet(perms ...string) Set {
	s := make(Set, len(perms))
	for _, p := range perms {
		if p = strings.TrimSpace(p); p != "" {
			s[p] = struct{}{}
		}
	}
	return s
}

// Can melaporkan apakah izin p dimiliki.
func (s Set) Can(p string) bool {
	if _, ok := s["*"]; ok {
		return true
	}
	if _, ok := s[p]; ok {
		return true
	}
	if i := strings.LastIndexByte(p, '.'); i > 0 {
		if _, ok := s[p[:i]+".*"]; ok {
			return true
		}
	}
	return false
}

// CanAny melaporkan apakah salah satu izin dimiliki.
func (s Set) CanAny(perms ...string) bool {
	for _, p := range perms {
		if s.Can(p) {
			return true
		}
	}
	return false
}

// List mengembalikan izin terurut (untuk respons /v1/me).
func (s Set) List() []string {
	out := make([]string, 0, len(s))
	for p := range s {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Izin yang sering dirujuk lintas modul.
const (
	FinanceView = "finance.view" // membuka field uang (💰)
)

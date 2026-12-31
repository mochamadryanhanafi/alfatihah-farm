package email

import (
	"net/http"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Register memasang handler; metadata rute (izin, 🔁) berasal dari indeks endpoint.
func (s *Service) Register(handle func(method, path string, h httpx.HandlerFunc)) {
	handle("GET", "/v1/settings/email", s.handleGet)
	handle("PUT", "/v1/settings/email", s.handleUpdate)
	handle("PATCH", "/v1/settings/email", s.handlePolicy)
	handle("POST", "/v1/settings/email/test", s.handleTest)
}

type overviewDTO struct {
	Configured        bool    `json:"configured"`
	Active            bool    `json:"active"`
	LinkReady         bool    `json:"link_ready"`
	Host              *string `json:"host"`
	Port              *int    `json:"port"`
	Username          *string `json:"username"`
	PasswordSet       bool    `json:"password_set"`
	SenderEmail       *string `json:"sender_email"`
	SenderName        *string `json:"sender_name"`
	TestedAt          *string `json:"tested_at"`
	LastSentAt        *string `json:"last_sent_at"`
	LastError         *string `json:"last_error"`
	LastErrorAt       *string `json:"last_error_at"`
	RequireFirstLogin bool    `json:"require_first_login"`
	RequireChangeCode bool    `json:"require_change_code"`
	FirstLoginPending int     `json:"first_login_pending"`
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) error {
	o, err := s.Get(r.Context())
	if err != nil {
		return err
	}
	d := overviewDTO{Configured: o.Configured, Active: o.Active, LinkReady: o.LinkReady, PasswordSet: o.Configured,
		TestedAt: stamp(o.TestedAt), LastSentAt: stamp(o.LastSentAt), LastError: o.LastError, LastErrorAt: stamp(o.LastErrorAt),
		RequireFirstLogin: o.RequireFirstLogin, RequireChangeCode: o.RequireChangeCode, FirstLoginPending: o.FirstLoginPending}
	if o.Configured {
		d.Host, d.Port, d.Username, d.SenderEmail, d.SenderName = &o.Host, &o.Port, &o.Username, &o.SenderEmail, &o.SenderName
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request) error {
	var in UpdateInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.Update(r.Context(), auth.From(r.Context()), in); err != nil {
		return err
	}
	return s.handleGet(w, r)
}

func (s *Service) handlePolicy(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RequireFirstLogin *bool  `json:"require_first_login"`
		RequireChangeCode *bool  `json:"require_change_code"`
		CurrentPassword   string `json:"current_password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.UpdatePolicy(r.Context(), auth.From(r.Context()), in.RequireFirstLogin, in.RequireChangeCode, in.CurrentPassword); err != nil {
		return err
	}
	return s.handleGet(w, r)
}

func (s *Service) handleTest(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		To string `json:"to"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.SendTest(r.Context(), auth.From(r.Context()), in.To); err != nil {
		return err
	}
	return s.handleGet(w, r)
}

func stamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.In(httpx.Jakarta).Format(time.RFC3339)
	return &s
}

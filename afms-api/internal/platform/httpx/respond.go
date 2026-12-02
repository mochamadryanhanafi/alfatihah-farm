// Package httpx berisi router, middleware, dan pembantu respons sesuai docs/API-CONVENTIONS.md.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"afms-api/internal/platform/apperr"
)

// HandlerFunc adalah handler yang mengembalikan error; penulisan galat dipusatkan di router.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Page adalah blok "page" pada respons daftar.
type Page struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
	Total      int     `json:"total"`
}

// Warning adalah peringatan yang tidak menggagalkan permintaan.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	Data     any       `json:"data"`
	Page     *Page     `json:"page,omitempty"`
	Summary  any       `json:"summary,omitempty"`
	Warnings []Warning `json:"warnings,omitempty"`
}

// JSON menulis { "data": … }.
func JSON(w http.ResponseWriter, status int, data any) error {
	return write(w, status, envelope{Data: data})
}

// JSONWithWarnings menulis { "data": …, "warnings": […] }.
func JSONWithWarnings(w http.ResponseWriter, status int, data any, warnings []Warning) error {
	return write(w, status, envelope{Data: data, Warnings: warnings})
}

// List menulis respons daftar: data + page + summary (summary boleh nil).
func List(w http.ResponseWriter, data any, page Page, summary any) error {
	return write(w, http.StatusOK, envelope{Data: data, Page: &page, Summary: summary})
}

// NoContent menulis 204.
func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func write(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

type errorBody struct {
	Error struct {
		Code      apperr.Code    `json:"code"`
		Message   string         `json:"message"`
		Fields    []apperr.Field `json:"fields,omitempty"`
		RequestID string         `json:"request_id"`
	} `json:"error"`
}

// WriteError menulis amplop galat dan mencatat galat 5xx.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	e := apperr.From(err)
	rid := RequestID(r.Context())
	if e.Status >= 500 {
		// Hanya galat server yang dicatat lengkap; tidak ada isi body/nominal di log.
		slog.ErrorContext(r.Context(), "galat server", "request_id", rid, "method", r.Method, "path", r.URL.Path, "err", e.Error())
	}
	if e.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(e.RetryAfter))
	}
	var body errorBody
	body.Error.Code, body.Error.Message, body.Error.Fields, body.Error.RequestID = e.Code, e.Message, e.Fields, rid
	_ = write(w, e.Status, body)
}

// maxBody membatasi ukuran body JSON (1 MiB).
const maxBody = 1 << 20

// maxMultipartBody membatasi body unggahan berkas pada jalur idempoten (PDF 10 MB + bagian formulir).
const maxMultipartBody = 12 << 20

// Decode membaca body JSON secara ketat: field tak dikenal dan data berlebih ditolak (400).
func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.BadRequest("Body permintaan kosong.")
		}
		return apperr.BadRequest("Body permintaan tidak valid.").Wrap(err)
	}
	if dec.More() {
		return apperr.BadRequest("Body permintaan tidak valid.")
	}
	return nil
}

type requestIDKey struct{}

// RequestID mengambil X-Request-Id permintaan dari context.
func RequestID(ctx context.Context) string {
	s, _ := ctx.Value(requestIDKey{}).(string)
	return s
}

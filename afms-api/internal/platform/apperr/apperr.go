// Package apperr mendefinisikan galat aplikasi yang dipetakan ke amplop galat API
// (docs/API-CONVENTIONS.md §6). Handler dan service mengembalikan *Error; lapisan
// HTTP yang menuliskannya ke respons.
package apperr

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

// Code adalah nilai error.code yang stabil dan dipakai klien untuk bercabang.
type Code string

const (
	CodeBadRequest            Code = "bad_request"
	CodeInvalidCredentials    Code = "invalid_credentials"
	CodeUnauthenticated       Code = "unauthenticated"
	CodeAccountInactive       Code = "account_inactive"
	CodePasswordChange        Code = "password_change_required"
	CodeForbidden             Code = "forbidden"
	CodeFarmForbidden         Code = "farm_forbidden"
	CodeNotFound              Code = "not_found"
	CodeStateConflict         Code = "state_conflict"
	CodeStaleVersion          Code = "stale_version"
	CodeIdempotencyBusy       Code = "idempotency_in_progress"
	CodeDuplicate             Code = "duplicate"
	CodeValidationFailed      Code = "validation_failed"
	CodePeriodClosed          Code = "period_closed"
	CodeInsufficientStock     Code = "insufficient_stock"
	CodeOutOfRange            Code = "out_of_range"
	CodeReferenceNotFound     Code = "reference_not_found"
	CodeEmailFailed           Code = "email_failed"
	CodeUpgradeRequired       Code = "upgrade_required"
	CodeRateLimited           Code = "rate_limited"
	CodeInternal              Code = "internal"
	CodeMaintenance           Code = "maintenance"
	CodeNotImplemented        Code = "not_implemented"
	FieldRequired                  = "required"
	FieldInvalid                   = "invalid"
	FieldTooLong                   = "too_long"
	FieldTooSmall                  = "too_small"
	FieldTooLarge                  = "too_large"
	FieldNotFound                  = "not_found"
	FieldNotAllowed                = "not_allowed"
	FieldDuplicate                 = "duplicate"
	FieldOutOfRange                = "out_of_range"
	FieldIdempotencyKeyReused      = "idempotency_key_reused"
)

// Field adalah satu galat pada field request.
type Field struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error adalah galat yang aman ditampilkan ke pengguna.
type Error struct {
	Status     int     // kode HTTP
	Code       Code    // error.code
	Message    string  // pesan Bahasa Indonesia siap tampil
	Fields     []Field // hanya untuk galat validasi
	RetryAfter int     // detik; >0 menulis header Retry-After
	cause      error   // galat asli, hanya untuk log
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.cause }

// Wrap menempelkan galat asli untuk log tanpa membocorkannya ke klien.
func (e *Error) Wrap(cause error) *Error { c := *e; c.cause = cause; return &c }

const msgForbidden = "Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya."

func newErr(status int, code Code, msg string) *Error {
	return &Error{Status: status, Code: code, Message: msg}
}

func BadRequest(msg string) *Error { return newErr(http.StatusBadRequest, CodeBadRequest, msg) }
func InvalidCredentials() *Error {
	return newErr(http.StatusUnauthorized, CodeInvalidCredentials, "Email atau password salah. Periksa kembali, lalu coba lagi.")
}
func Unauthenticated() *Error {
	return newErr(http.StatusUnauthorized, CodeUnauthenticated, "Sesi Anda berakhir. Demi keamanan, silakan masuk kembali untuk melanjutkan.")
}
func AccountInactive() *Error {
	return newErr(http.StatusForbidden, CodeAccountInactive, "Akun Anda nonaktif. Hubungi admin farm untuk mengaktifkannya.")
}

// PasswordChangeRequired: password sementara belum diganti pemiliknya (01 §5.24).
func PasswordChangeRequired() *Error {
	return newErr(http.StatusForbidden, CodePasswordChange, "Password sementara harus diganti dulu. Buka AFMS di browser untuk memverifikasi email dan membuat password baru.") // ⚠ copy usulan
}
func EmailFailed(msg string) *Error {
	return newErr(http.StatusUnprocessableEntity, CodeEmailFailed, msg)
}
func Forbidden() *Error {
	return newErr(http.StatusForbidden, CodeForbidden, msgForbidden)
}
func FarmForbidden() *Error {
	return newErr(http.StatusForbidden, CodeFarmForbidden, msgForbidden)
}
func NotFound() *Error {
	return newErr(http.StatusNotFound, CodeNotFound, "Data tidak ditemukan. Data yang Anda buka mungkin sudah dihapus atau dipindahkan.")
}
func StateConflict(msg string) *Error {
	return newErr(http.StatusConflict, CodeStateConflict, msg)
}
func StaleVersion() *Error {
	return newErr(http.StatusConflict, CodeStaleVersion, "Data sudah diubah pengguna lain. Muat ulang, lalu coba lagi.")
}
func Duplicate(msg string) *Error { return newErr(http.StatusConflict, CodeDuplicate, msg) }
func UpgradeRequired() *Error {
	return newErr(http.StatusUpgradeRequired, CodeUpgradeRequired, "Aplikasi perlu diperbarui. Versi ini sudah tidak didukung. Perbarui aplikasi untuk melanjutkan.")
}
func RateLimited(retryAfter int) *Error {
	e := newErr(http.StatusTooManyRequests, CodeRateLimited, "Terlalu banyak percobaan. Tunggu 1 menit, lalu coba lagi.")
	e.RetryAfter = retryAfter
	return e
}
func Internal(cause error) *Error {
	// Pelanggaran pemicu penjaga (check_violation bernama) = konflik keadaan (409), bukan galat server. Dipetakan di
	// sini karena service biasanya sudah membungkus galat basis data dengan Internal sebelum sampai ke From.
	var pe *pgconn.PgError
	if errors.As(cause, &pe) && pe.Code == "23514" && lockedBySalesOrder[pe.ConstraintName] {
		return StateConflict(pe.Message)
	}
	return newErr(http.StatusInternalServerError, CodeInternal, "Server tidak dapat dihubungi. Aplikasi belum bisa terhubung ke server. Coba lagi beberapa saat lagi.").Wrap(cause)
}
func Maintenance(retryAfter int) *Error {
	e := newErr(http.StatusServiceUnavailable, CodeMaintenance, "Sedang pemeliharaan. Sistem sedang diperbarui. Silakan coba lagi nanti.")
	e.RetryAfter = retryAfter
	return e
}
func NotImplemented() *Error {
	return newErr(http.StatusNotImplemented, CodeNotImplemented, "Endpoint belum diimplementasikan")
}

// Unprocessable membuat galat 422 dengan kode bisnis tertentu (period_closed, insufficient_stock, …).
func Unprocessable(code Code, msg string, fields ...Field) *Error {
	e := newErr(http.StatusUnprocessableEntity, code, msg)
	e.Fields = fields
	return e
}

// Validation mengumpulkan galat field; kosong berarti lolos.
type Validation struct{ fields []Field }

func (v *Validation) Add(field, code, msg string) {
	v.fields = append(v.fields, Field{Field: field, Code: code, Message: msg})
}

// Check menambahkan galat bila ok == false.
func (v *Validation) Check(ok bool, field, code, msg string) {
	if !ok {
		v.Add(field, code, msg)
	}
}

func (v *Validation) Failed() bool { return len(v.fields) > 0 }

// Err mengembalikan *Error 422 atau nil. Dikembalikan sebagai error agar nil tetap nil.
func (v *Validation) Err() error {
	if !v.Failed() {
		return nil
	}
	return Unprocessable(CodeValidationFailed, "Ada isian yang belum benar.", v.fields...)
}

// lockedBySalesOrder: pemicu basis data (migrasi 0870) yang menolak ternak terikat SO aktif dipotong/dimutasi lewat
// jalur yang tidak memeriksanya lebih dulu. Pesannya sudah berbahasa Indonesia dan aman ditampilkan.
var lockedBySalesOrder = map[string]bool{
	"slaughter_item_locked_by_sales_order": true,
	"livestock_locked_by_sales_order":      true,
}

// From mengubah error apa pun menjadi *Error; galat tak dikenal menjadi 500.
func From(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return Internal(err)
}

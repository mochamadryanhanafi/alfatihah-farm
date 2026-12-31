package backup

import (
	"net/http"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Register memasang handler; metadata rute (izin, 🔁) berasal dari indeks endpoint.
func (s *Service) Register(handle func(method, path string, h httpx.HandlerFunc)) {
	handle("GET", "/v1/settings/backups", s.handleList)
	handle("POST", "/v1/settings/backups", s.handleCreate)
	handle("PUT", "/v1/settings/backups/drive", s.handleSetDrive)
}

type userDTO struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

type backupDTO struct {
	ID             string   `json:"id"`
	Trigger        string   `json:"trigger"`
	Status         string   `json:"status"`
	RequestedBy    *userDTO `json:"requested_by"`
	CreatedAt      string   `json:"created_at"`
	FinishedAt     *string  `json:"finished_at"`
	DatabaseSize   *int64   `json:"database_size"`
	PhotoCount     *int     `json:"photo_count"`
	PhotoSize      *int64   `json:"photo_size"`
	NewPhotoCount  *int     `json:"new_photo_count"`
	LocalAvailable bool     `json:"local_available"`
	DriveStatus    *string  `json:"drive_status"`
	Message        *string  `json:"message"`
}

type overviewDTO struct {
	Enabled       bool        `json:"enabled"`
	DriveEnabled  bool        `json:"drive_enabled"`
	DriveSource   *string     `json:"drive_source"`
	ScheduleTime  string      `json:"schedule_time"`
	KeepDays      int         `json:"keep_days"`
	IsRunning     bool        `json:"is_running"`
	LastSuccessAt *string     `json:"last_success_at"`
	Items         []backupDTO `json:"items"`
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) error {
	o, err := s.List(r.Context())
	if err != nil {
		return err
	}
	out := overviewDTO{Enabled: o.Enabled, DriveEnabled: o.DriveEnabled, DriveSource: o.DriveSource, ScheduleTime: scheduleTime, KeepDays: keepDays,
		IsRunning: o.IsRunning, LastSuccessAt: timePtr(o.LastSuccessAt), Items: make([]backupDTO, 0, len(o.Items))}
	for i := range o.Items {
		out.Items = append(out.Items, toDTO(&o.Items[i]))
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) error {
	b, err := s.Create(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusAccepted, toDTO(b))
}

func (s *Service) handleSetDrive(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		URL             string `json:"url"`
		Secret          string `json:"secret"`
		CurrentPassword string `json:"current_password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.SetDrive(r.Context(), auth.From(r.Context()), in.URL, in.Secret, in.CurrentPassword); err != nil {
		return err
	}
	return s.handleList(w, r)
}

func toDTO(b *Backup) backupDTO {
	d := backupDTO{ID: b.ID, Trigger: b.Trigger, Status: b.Status, CreatedAt: *timePtr(&b.CreatedAt), FinishedAt: timePtr(b.FinishedAt),
		DatabaseSize: b.DatabaseSize, PhotoCount: b.PhotoCount, PhotoSize: b.PhotoSize, NewPhotoCount: b.NewPhotoCount,
		LocalAvailable: b.LocalAvailable, DriveStatus: b.DriveStatus, Message: b.Message}
	if b.RequestedByID != nil {
		d.RequestedBy = &userDTO{ID: *b.RequestedByID, Name: b.RequestedBy}
	}
	return d
}

func timePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.In(httpx.Jakarta).Format(time.RFC3339)
	return &s
}

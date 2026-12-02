package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"drbear/internal/domain"
	"golang.org/x/net/websocket"
)

type Booking interface {
	Doctors(context.Context) ([]domain.Doctor, error)
	Slots(context.Context, int64) ([]time.Time, error)
	Visits(context.Context, string) ([]domain.VisitDetails, error)
	Create(context.Context, string, int64, time.Time) (domain.Visit, error)
	Reschedule(context.Context, string, int64, time.Time) (domain.Visit, error)
	Cancel(context.Context, string, int64) (domain.Visit, error)
}

type VisitUpdates interface {
	SubscribeVisits(context.Context, string) (<-chan string, error)
}

type Handler struct {
	booking       Booking
	updates       VisitUpdates
	healthCheck   func(context.Context) (map[string]string, error)
	secureCookies bool
}

func New(booking Booking, updates VisitUpdates, healthCheck func(context.Context) (map[string]string, error), secureCookies bool) *Handler {
	return &Handler{booking: booking, updates: updates, healthCheck: healthCheck, secureCookies: secureCookies}
}

func (a *Handler) Routes(staticDir string, metrics http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/doctors", a.doctors)
	mux.HandleFunc("GET /api/doctors/{id}/slots", a.slots)
	mux.HandleFunc("GET /api/visits", a.visits)
	mux.HandleFunc("POST /api/visits", a.create)
	mux.HandleFunc("PATCH /api/visits/{id}", a.reschedule)
	mux.HandleFunc("DELETE /api/visits/{id}", a.cancel)
	mux.Handle("GET /api/events", websocket.Server{Handshake: sameOrigin, Handler: a.events})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { fail(w, 404, "Endpoint not found") })
	if metrics != nil {
		mux.Handle("GET /metrics", metrics)
	}
	mux.Handle("/", static(staticDir))
	return mux
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		fail(w, 404, "This visit or doctor is no longer available.")
	case errors.Is(err, domain.ErrDoctorNotFound):
		fail(w, 404, "Doctor not found.")
	case errors.Is(err, domain.ErrSlotTaken):
		fail(w, 409, "That time was just booked. Choose another time.")
	case errors.Is(err, domain.ErrInvalidSlot):
		fail(w, 400, "Choose a time from the available slots.")
	default:
		slog.Error("request failed", "error", err)
		fail(w, 500, "Something went wrong. Try again.")
	}
}

func (a *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	states, err := a.healthCheck(ctx)
	if err != nil {
		fail(w, 503, "Database unavailable")
		return
	}
	respond(w, 200, states)
}

func (a *Handler) doctors(w http.ResponseWriter, r *http.Request) {
	data, err := a.booking.Doctors(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, data)
}

func (a *Handler) slots(w http.ResponseWriter, r *http.Request) {
	data, err := a.booking.Slots(r.Context(), pathID(r))
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, data)
}

func (a *Handler) visits(w http.ResponseWriter, r *http.Request) {
	id := a.session(w, r)
	if id == "" {
		return
	}
	data, err := a.booking.Visits(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, data)
}

type visitInput struct {
	DoctorID int64     `json:"doctor_id"`
	StartsAt time.Time `json:"starts_at"`
}

func readSlot(w http.ResponseWriter, r *http.Request) (visitInput, bool) {
	var body visitInput
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid appointment data.")
		return body, false
	}
	return body, true
}

func (a *Handler) create(w http.ResponseWriter, r *http.Request) {
	if !mutationAllowed(w, r) {
		return
	}
	body, ok := readSlot(w, r)
	if !ok {
		return
	}
	id := a.session(w, r)
	if id == "" {
		return
	}
	visit, err := a.booking.Create(r.Context(), id, body.DoctorID, body.StartsAt)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 201, visit)
}

func (a *Handler) reschedule(w http.ResponseWriter, r *http.Request) {
	if !mutationAllowed(w, r) {
		return
	}
	id := owner(r)
	if id == "" {
		fail(w, 404, "Visit not found.")
		return
	}
	body, ok := readSlot(w, r)
	if !ok {
		return
	}
	visit, err := a.booking.Reschedule(r.Context(), id, pathID(r), body.StartsAt)
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, visit)
}

func (a *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	if !mutationAllowed(w, r) {
		return
	}
	id := owner(r)
	if id == "" {
		fail(w, 404, "Visit not found.")
		return
	}
	visit, err := a.booking.Cancel(r.Context(), id, pathID(r))
	if err != nil {
		handleError(w, err)
		return
	}
	respond(w, 200, visit)
}
func static(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		path := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if _, err := os.Stat(path); os.IsNotExist(err) && !strings.Contains(filepath.Base(path), ".") {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Debug("response interrupted", "error", err)
	}
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func sameOrigin(_ *websocket.Config, r *http.Request) error {
	if !allowedOrigin(r) {
		return errors.New("origin mismatch")
	}
	return nil
}

func allowedOrigin(r *http.Request) bool {
	origin, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && (origin.Scheme == "http" || origin.Scheme == "https") && strings.EqualFold(origin.Host, r.Host)
}

func owner(r *http.Request) string {
	c, err := r.Cookie("drbear_session")
	if err != nil || len(c.Value) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(c.Value); err != nil {
		return ""
	}
	return c.Value
}

func (a *Handler) session(w http.ResponseWriter, r *http.Request) string {
	if existing := owner(r); existing != "" {
		return existing
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		fail(w, 500, "Could not start session.")
		return ""
	}
	id := hex.EncodeToString(key[:])
	http.SetCookie(w, &http.Cookie{Name: "drbear_session", Value: id, Path: "/", HttpOnly: true, Secure: a.secureCookies, SameSite: http.SameSiteStrictMode, MaxAge: 86400 * 30})
	return id
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func mutationAllowed(w http.ResponseWriter, r *http.Request) bool {
	if !allowedOrigin(r) {
		fail(w, 403, "Origin not allowed.")
		return false
	}
	return true
}

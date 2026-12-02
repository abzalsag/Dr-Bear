package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"drbear/internal/domain"
)

type Store interface {
	Doctors(context.Context) ([]domain.Doctor, error)
	BookedTimes(context.Context, int64) ([]time.Time, error)
	Visits(context.Context, string) ([]domain.VisitDetails, error)
	Create(context.Context, string, int64, time.Time) (domain.Visit, error)
	Reschedule(context.Context, string, int64, time.Time) (domain.Visit, error)
	Cancel(context.Context, string, int64) (domain.Visit, error)
	Visit(context.Context, string, int64) (domain.Visit, error)
}

type Cache interface {
	ReadDoctors(context.Context) ([]domain.Doctor, bool)
	StoreDoctors(context.Context, []domain.Doctor)
}

type Events interface {
	PublishVisitChange(context.Context, string) error
}

type Booking struct {
	store  Store
	cache  Cache
	events Events
	zone   *time.Location
	now    func() time.Time
}

func NewBooking(store Store, cache Cache, events Events, zone *time.Location) *Booking {
	return &Booking{store: store, cache: cache, events: events, zone: zone, now: time.Now}
}

func (s *Booking) Doctors(ctx context.Context) ([]domain.Doctor, error) {
	if s.cache != nil {
		if doctors, ok := s.cache.ReadDoctors(ctx); ok {
			return doctors, nil
		}
	}
	doctors, err := s.store.Doctors(ctx)
	if err == nil && s.cache != nil {
		s.cache.StoreDoctors(ctx, doctors)
	}
	return doctors, err
}

func (s *Booking) Slots(ctx context.Context, doctor int64) ([]time.Time, error) {
	booked, err := s.store.BookedTimes(ctx, doctor)
	if err != nil {
		return nil, err
	}
	taken := make(map[int64]bool, len(booked))
	for _, at := range booked {
		taken[at.Unix()] = true
	}
	free := []time.Time{}
	for _, at := range s.schedule(s.now()) {
		if !taken[at.Unix()] {
			free = append(free, at)
		}
	}
	return free, nil
}

func (s *Booking) Visits(ctx context.Context, owner string) ([]domain.VisitDetails, error) {
	return s.store.Visits(ctx, owner)
}

func (s *Booking) Create(ctx context.Context, owner string, id int64, at time.Time) (domain.Visit, error) {
	if !s.validSlot(at) {
		return domain.Visit{}, domain.ErrInvalidSlot
	}
	visit, err := s.store.Create(ctx, owner, id, at)
	if err == nil {
		s.broadcast(ctx, owner)
	}
	return visit, err
}

func (s *Booking) Reschedule(ctx context.Context, owner string, id int64, at time.Time) (domain.Visit, error) {
	if !s.validSlot(at) {
		return domain.Visit{}, domain.ErrInvalidSlot
	}
	visit, err := s.store.Reschedule(ctx, owner, id, at)
	if err == nil {
		s.broadcast(ctx, owner)
	}
	return visit, err
}

func (s *Booking) Cancel(ctx context.Context, owner string, id int64) (domain.Visit, error) {
	visit, err := s.store.Cancel(ctx, owner, id)
	if errors.Is(err, domain.ErrNotFound) {
		existing, lookupErr := s.store.Visit(ctx, owner, id)
		switch {
		case lookupErr == nil && existing.Status == "cancelled":
			return existing, nil
		case lookupErr != nil && !errors.Is(lookupErr, domain.ErrNotFound):
			return domain.Visit{}, lookupErr
		}
	}
	if err == nil {
		s.broadcast(ctx, owner)
	}
	return visit, err
}

func (s *Booking) validSlot(at time.Time) bool {
	for _, slot := range s.schedule(s.now()) {
		if slot.Equal(at) {
			return true
		}
	}
	return false
}

func (s *Booking) schedule(now time.Time) []time.Time {
	today := now.In(s.zone)
	var slots []time.Time
	for d := 0; d < 14; d++ {
		day := today.AddDate(0, 0, d)
		if day.Weekday() == time.Sunday {
			continue
		}
		for _, hour := range []int{9, 10, 11, 14, 15, 16} {
			at := time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, s.zone)
			if at.After(now.Add(5 * time.Minute)) {
				slots = append(slots, at)
			}
		}
	}
	return slots
}

func (s *Booking) broadcast(ctx context.Context, owner string) {
	if s.events == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := s.events.PublishVisitChange(ctx, owner); err != nil {
		slog.Warn("could not publish appointment update")
	}
}

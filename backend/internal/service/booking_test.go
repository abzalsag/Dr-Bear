package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"drbear/internal/domain"
)

type testStore struct {
	Store
	booked      []time.Time
	createCalls int
}

func (s *testStore) BookedTimes(context.Context, int64) ([]time.Time, error) { return s.booked, nil }
func (s *testStore) Create(_ context.Context, _ string, doctor int64, at time.Time) (domain.Visit, error) {
	s.createCalls++
	return domain.Visit{DoctorID: doctor, StartsAt: at, Status: "confirmed"}, nil
}

func TestBookingRespectsPublishedSlots(t *testing.T) {
	zone := time.FixedZone("Almaty", 5*60*60)
	now := time.Date(2026, time.December, 2, 9, 56, 0, 0, zone)
	booked := time.Date(2026, time.December, 2, 11, 0, 0, 0, zone)
	store := &testStore{booked: []time.Time{booked.UTC()}}
	booking := NewBooking(store, nil, nil, zone)
	booking.now = func() time.Time { return now }

	slots, err := booking.Slots(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{14, 15, 16}
	var got []int
	for _, slot := range slots {
		if slot.Weekday() == time.Sunday {
			t.Fatalf("Sunday slot: %s", slot)
		}
		if slot.Day() == now.Day() {
			got = append(got, slot.Hour())
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("today's slots = %v, want %v", got, want)
	}

	if _, err := booking.Create(t.Context(), "owner", 1, now.Add(4*time.Minute)); !errors.Is(err, domain.ErrInvalidSlot) || store.createCalls != 0 {
		t.Fatalf("invalid slot passed to repository: calls=%d error=%v", store.createCalls, err)
	}
	if _, err := booking.Create(t.Context(), "owner", 1, slots[0].UTC()); err != nil || store.createCalls != 1 {
		t.Fatalf("valid slot was not forwarded: calls=%d error=%v", store.createCalls, err)
	}
}

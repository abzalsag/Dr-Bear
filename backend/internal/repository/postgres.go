package repository

import (
	"context"
	"errors"
	"time"

	"drbear/internal/domain"
	store "drbear/internal/repository/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Postgres struct {
	queries *store.Queries
}

func NewPostgres(db store.DBTX) *Postgres { return &Postgres{queries: store.New(db)} }

func (p *Postgres) Doctors(ctx context.Context) ([]domain.Doctor, error) {
	rows, err := p.queries.ListDoctors(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	doctors := make([]domain.Doctor, 0, len(rows))
	for _, row := range rows {
		doctors = append(doctors, domain.Doctor(row))
	}
	return doctors, nil
}

func (p *Postgres) BookedTimes(ctx context.Context, id int64) ([]time.Time, error) {
	if _, err := p.queries.GetDoctor(ctx, id); err != nil {
		return nil, mapError(err)
	}
	rows, err := p.queries.BookedTimes(ctx, id)
	if err != nil {
		return nil, mapError(err)
	}
	booked := make([]time.Time, 0, len(rows))
	for _, row := range rows {
		booked = append(booked, row.Time)
	}
	return booked, nil
}

func (p *Postgres) Visits(ctx context.Context, owner string) ([]domain.VisitDetails, error) {
	rows, err := p.queries.ListVisits(ctx, owner)
	if err != nil {
		return nil, mapError(err)
	}
	visits := make([]domain.VisitDetails, 0, len(rows))
	for _, r := range rows {
		visits = append(visits, domain.VisitDetails{Visit: visit(r.ID, r.DoctorID, r.StartsAt, r.Status), Name: r.Name, Specialty: r.Specialty, Clinic: r.Clinic})
	}
	return visits, nil
}

func (p *Postgres) Create(ctx context.Context, owner string, doctor int64, at time.Time) (domain.Visit, error) {
	r, err := p.queries.CreateVisit(ctx, store.CreateVisitParams{Owner: owner, DoctorID: doctor, StartsAt: timestamp(at)})
	return visit(r.ID, r.DoctorID, r.StartsAt, r.Status), mapError(err)
}

func (p *Postgres) Reschedule(ctx context.Context, owner string, id int64, at time.Time) (domain.Visit, error) {
	r, err := p.queries.RescheduleVisit(ctx, store.RescheduleVisitParams{Owner: owner, ID: id, StartsAt: timestamp(at)})
	return visit(r.ID, r.DoctorID, r.StartsAt, r.Status), mapError(err)
}

func (p *Postgres) Cancel(ctx context.Context, owner string, id int64) (domain.Visit, error) {
	r, err := p.queries.CancelVisit(ctx, store.CancelVisitParams{Owner: owner, ID: id})
	return visit(r.ID, r.DoctorID, r.StartsAt, r.Status), mapError(err)
}

func (p *Postgres) Visit(ctx context.Context, owner string, id int64) (domain.Visit, error) {
	r, err := p.queries.GetVisit(ctx, store.GetVisitParams{Owner: owner, ID: id})
	return visit(r.ID, r.DoctorID, r.StartsAt, r.Status), mapError(err)
}

func timestamp(at time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: at, Valid: true} }

func visit(id, doctor int64, at pgtype.Timestamptz, status string) domain.Visit {
	return domain.Visit{ID: id, DoctorID: doctor, StartsAt: at.Time, Status: status}
}

func mapError(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "one_active_visit_per_slot":
		return domain.ErrSlotTaken
	case errors.As(err, &pg) && pg.Code == "23503":
		return domain.ErrDoctorNotFound
	default:
		return err
	}
}

-- name: ListDoctors :many
SELECT * FROM doctors ORDER BY id;

-- name: GetDoctor :one
SELECT * FROM doctors WHERE id = $1;

-- name: BookedTimes :many
SELECT starts_at FROM appointments
WHERE doctor_id = $1 AND starts_at > now() AND status = 'confirmed';

-- name: ListVisits :many
SELECT a.id, a.doctor_id, a.starts_at, a.status, d.name, d.specialty, d.clinic
FROM appointments a JOIN doctors d ON a.doctor_id = d.id
WHERE a.owner = $1 ORDER BY a.starts_at, a.id;

-- name: CreateVisit :one
INSERT INTO appointments(owner, doctor_id, starts_at)
VALUES ($1, $2, $3) RETURNING id, doctor_id, starts_at, status;

-- name: RescheduleVisit :one
UPDATE appointments SET starts_at = $1
WHERE id = $2 AND owner = $3 AND status = 'confirmed' AND starts_at > now()
RETURNING id, doctor_id, starts_at, status;

-- name: CancelVisit :one
UPDATE appointments SET status = 'cancelled'
WHERE id = $1 AND owner = $2 AND status = 'confirmed' AND starts_at > now()
RETURNING id, doctor_id, starts_at, status;

-- name: GetVisit :one
SELECT id, doctor_id, starts_at, status FROM appointments WHERE id = $1 AND owner = $2;

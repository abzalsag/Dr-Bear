CREATE TABLE doctors (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name text NOT NULL,
  specialty text NOT NULL,
  clinic text NOT NULL,
  initials text NOT NULL,
  price integer NOT NULL CHECK (price >= 0),
  rating text NOT NULL,
  bio text NOT NULL
);
CREATE TABLE appointments (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  owner text NOT NULL,
  doctor_id bigint NOT NULL REFERENCES doctors(id),
  starts_at timestamptz NOT NULL,
  status text NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX one_active_visit_per_slot ON appointments(doctor_id, starts_at) WHERE status = 'confirmed';
CREATE INDEX appointments_owner ON appointments(owner, starts_at);
INSERT INTO doctors(name,specialty,clinic,initials,price,rating,bio) VALUES
('Dr. Aruzhan Zhunisova','General practice','Dr. Bear Clinic','AZ',8000,'4.9','Routine visits and preventive care. 12 years of experience.'),
('Dr. Murat Omarov','General practice','Dr. Bear Clinic','MO',9000,'4.8','Primary care and follow-up visits. 9 years of experience.'),
('Dr. Amina Sadykova','Cardiology','Dr. Bear Clinic','AS',12000,'5.0','Consultations for heart and vascular health.'),
('Dr. Dana Karimova','Pediatrics','Dr. Bear Clinic','DK',10000,'4.9','Routine visits for children and teens.');

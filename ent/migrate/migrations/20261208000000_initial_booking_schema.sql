-- Initial meeting room booking schema. Apply manually with Atlas; never at startup.
-- UUID generation and room/time exclusion need these PostgreSQL extensions.
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TYPE user_role AS ENUM ('USER', 'ADMIN');
CREATE TYPE booking_status AS ENUM ('CONFIRMED', 'CHECKED_IN', 'COMPLETED', 'CANCELLED', 'RELEASED');
CREATE TYPE booking_event_type AS ENUM ('CREATED', 'UPDATED', 'CANCELLED', 'CHECKED_IN', 'COMPLETED', 'AUTO_RELEASED');
CREATE TYPE notification_type AS ENUM ('BOOKING_CREATED', 'BOOKING_UPDATED', 'BOOKING_CANCELLED', 'BOOKING_REMINDER', 'BOOKING_RELEASED');
CREATE TYPE notification_status AS ENUM ('PENDING', 'PROCESSING', 'SENT', 'FAILED', 'CANCELLED');

CREATE TABLE users (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  full_name varchar(150) NOT NULL,
  email varchar(254) NOT NULL UNIQUE,
  password_hash varchar(255) NOT NULL,
  role user_role NOT NULL DEFAULT 'USER'
);


CREATE TABLE rooms (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  code varchar(50) NOT NULL UNIQUE,
  name varchar(150) NOT NULL,
  location varchar(255) NOT NULL,
  capacity integer NOT NULL,
  description text,
  CONSTRAINT rooms_positive_capacity CHECK (capacity > 0)
);


CREATE TABLE booking_series (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  room_id uuid NOT NULL,
  user_id uuid NOT NULL,
  title varchar(200) NOT NULL,
  description text,
  timezone varchar(100) NOT NULL DEFAULT 'Asia/Jakarta',
  starts_at timestamptz NOT NULL,
  duration_minutes integer NOT NULL,
  recurrence_rule text NOT NULL,
  CONSTRAINT series_positive_duration CHECK (duration_minutes > 0),
  CONSTRAINT booking_series_room_id_fkey FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE RESTRICT,
  CONSTRAINT booking_series_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE INDEX booking_series_user_id_idx ON booking_series (user_id);
CREATE INDEX booking_series_room_id_idx ON booking_series (room_id);

CREATE TABLE bookings (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  room_id uuid NOT NULL,
  user_id uuid NOT NULL,
  series_id uuid,
  original_starts_at timestamptz,
  title varchar(200) NOT NULL,
  description text,
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL,
  status booking_status NOT NULL DEFAULT 'CONFIRMED',
  check_in_deadline_at timestamptz NOT NULL,
  checked_in_at timestamptz,
  cancelled_at timestamptz,
  cancellation_reason text,
  released_at timestamptz,
  CONSTRAINT bookings_valid_interval CHECK (ends_at > starts_at),
  CONSTRAINT bookings_valid_check_in_deadline CHECK (check_in_deadline_at >= starts_at AND check_in_deadline_at < ends_at),
  CONSTRAINT bookings_valid_occurrence CHECK ((series_id IS NULL AND original_starts_at IS NULL) OR (series_id IS NOT NULL AND original_starts_at IS NOT NULL)),
  CONSTRAINT bookings_room_id_fkey FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE RESTRICT,
  CONSTRAINT bookings_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  CONSTRAINT bookings_series_id_fkey FOREIGN KEY (series_id) REFERENCES booking_series(id) ON DELETE RESTRICT
);

CREATE INDEX bookings_room_id_starts_at_idx ON bookings (room_id, starts_at);
CREATE INDEX bookings_user_id_starts_at_idx ON bookings (user_id, starts_at);
CREATE INDEX bookings_status_check_in_deadline_at_idx ON bookings (status, check_in_deadline_at);
CREATE UNIQUE INDEX bookings_unique_occurrence ON bookings (series_id, original_starts_at);

CREATE TABLE booking_histories (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  booking_id uuid NOT NULL,
  actor_user_id uuid,
  event_type booking_event_type NOT NULL,
  before_data jsonb,
  after_data jsonb NOT NULL,
  reason text,
  CONSTRAINT booking_histories_booking_id_fkey FOREIGN KEY (booking_id) REFERENCES bookings(id) ON DELETE RESTRICT,
  CONSTRAINT booking_histories_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE INDEX booking_histories_booking_id_created_at_idx ON booking_histories (booking_id, created_at);

CREATE TABLE notifications (
  id uuid NOT NULL DEFAULT uuid_generate_v4() PRIMARY KEY,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  updated_by varchar NOT NULL DEFAULT 'SYSTEM'::character varying,
  booking_id uuid NOT NULL,
  booking_history_id uuid NOT NULL,
  recipient_user_id uuid NOT NULL,
  type notification_type NOT NULL,
  channel varchar(20) NOT NULL DEFAULT 'EMAIL',
  recipient_address varchar(254) NOT NULL,
  payload jsonb NOT NULL,
  status notification_status NOT NULL DEFAULT 'PENDING',
  scheduled_at timestamptz NOT NULL,
  sent_at timestamptz,
  attempts integer NOT NULL DEFAULT 0,
  locked_until timestamptz,
  last_error text,
  deduplication_key varchar(255) NOT NULL UNIQUE,
  CONSTRAINT notifications_nonnegative_attempts CHECK (attempts >= 0),
  CONSTRAINT notifications_booking_id_fkey FOREIGN KEY (booking_id) REFERENCES bookings(id) ON DELETE RESTRICT,
  CONSTRAINT notifications_booking_history_id_fkey FOREIGN KEY (booking_history_id) REFERENCES booking_histories(id) ON DELETE RESTRICT,
  CONSTRAINT notifications_recipient_user_id_fkey FOREIGN KEY (recipient_user_id) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE INDEX notifications_status_scheduled_at_idx ON notifications (status, scheduled_at);
CREATE INDEX notifications_booking_id_idx ON notifications (booking_id);
CREATE INDEX notifications_booking_history_id_idx ON notifications (booking_history_id);
CREATE INDEX notifications_recipient_user_id_idx ON notifications (recipient_user_id);

-- Half-open intervals allow adjacent bookings. Status alone controls slot release.
-- Soft deletion and is_active deliberately do not bypass conflict protection.
ALTER TABLE bookings ADD CONSTRAINT bookings_no_room_overlap
  EXCLUDE USING gist (
    room_id WITH =,
    tstzrange(starts_at, ends_at, '[)') WITH &&
  ) WHERE (status IN ('CONFIRMED', 'CHECKED_IN'));

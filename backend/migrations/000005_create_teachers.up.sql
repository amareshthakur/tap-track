CREATE TABLE teachers (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    department_id  uuid        NOT NULL REFERENCES departments (id) ON DELETE RESTRICT,
    employee_id    text        NOT NULL CHECK (length(employee_id) BETWEEN 1 AND 50),
    first_name     text        NOT NULL CHECK (length(first_name) BETWEEN 1 AND 100),
    middle_name    text                 CHECK (length(middle_name) BETWEEN 1 AND 100),
    last_name      text        NOT NULL CHECK (length(last_name) BETWEEN 1 AND 100),
    email          text        NOT NULL CHECK (length(email) BETWEEN 3 AND 254),
    designation    text        NOT NULL CHECK (length(designation) BETWEEN 2 AND 100),
    specialization text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX teachers_employee_id_key ON teachers (employee_id);
CREATE UNIQUE INDEX teachers_email_key ON teachers (lower(email));
-- Postgres does not index foreign key columns by itself.
CREATE INDEX teachers_department_id_idx ON teachers (department_id);

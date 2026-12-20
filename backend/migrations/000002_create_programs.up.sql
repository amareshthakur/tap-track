CREATE TABLE programs (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    department_id uuid        NOT NULL REFERENCES departments (id) ON DELETE RESTRICT,
    name          text        NOT NULL CHECK (length(name) BETWEEN 2 AND 150),
    code          text        NOT NULL CHECK (code ~ '^[A-Z]{2,10}$'),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- A program code (BCT, BCE, ...) is unique in the whole college.
CREATE UNIQUE INDEX programs_code_key ON programs (code);
-- Two programs in one department cannot have the same name.
CREATE UNIQUE INDEX programs_department_name_key ON programs (department_id, lower(name));

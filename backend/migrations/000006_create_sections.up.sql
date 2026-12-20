-- A section is one group of students inside a semester batch: A, B, C ...
-- Every semester has at least one section. A program with one group
-- just has section "A".
CREATE TABLE sections (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    semester_id uuid        NOT NULL REFERENCES semesters (id) ON DELETE RESTRICT,
    name        text        NOT NULL CHECK (name ~ '^[A-Z]{1,2}$'),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT sections_semester_name_key UNIQUE (semester_id, name),
    -- For the composite foreign key from students (same idea as semesters).
    CONSTRAINT sections_id_semester_key UNIQUE (id, semester_id)
);

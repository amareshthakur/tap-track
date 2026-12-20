CREATE TABLE subjects (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    program_id  uuid        NOT NULL,
    semester_id uuid        NOT NULL,
    name        text        NOT NULL CHECK (length(name) BETWEEN 2 AND 150),
    code        text        NOT NULL CHECK (code ~ '^[A-Z]{2,6} ?[0-9]{3}$'),
    is_elective boolean     NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    -- The semester must belong to the same program (composite foreign key).
    CONSTRAINT subjects_semester_program_fkey FOREIGN KEY (semester_id, program_id)
        REFERENCES semesters (id, program_id) ON DELETE RESTRICT,
    CONSTRAINT subjects_program_code_key UNIQUE (program_id, code)
);

CREATE UNIQUE INDEX subjects_semester_name_key ON subjects (semester_id, lower(name));

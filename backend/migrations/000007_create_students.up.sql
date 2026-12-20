CREATE TABLE students (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    program_id  uuid        NOT NULL,
    semester_id uuid        NOT NULL,
    section_id  uuid        NOT NULL,
    roll_no     text        NOT NULL CHECK (length(roll_no) BETWEEN 1 AND 50),
    first_name  text        NOT NULL CHECK (length(first_name) BETWEEN 1 AND 100),
    middle_name text                 CHECK (length(middle_name) BETWEEN 1 AND 100),
    last_name   text        NOT NULL CHECK (length(last_name) BETWEEN 1 AND 100),
    email       text        NOT NULL CHECK (length(email) BETWEEN 3 AND 254),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT students_semester_program_fkey FOREIGN KEY (semester_id, program_id)
        REFERENCES semesters (id, program_id) ON DELETE RESTRICT,
    -- The section must belong to the same semester.
    CONSTRAINT students_section_semester_fkey FOREIGN KEY (section_id, semester_id)
        REFERENCES sections (id, semester_id) ON DELETE RESTRICT,
    CONSTRAINT students_program_roll_no_key UNIQUE (program_id, roll_no)
);

CREATE UNIQUE INDEX students_email_key ON students (lower(email));
CREATE INDEX students_semester_id_idx ON students (semester_id);
CREATE INDEX students_section_id_idx ON students (section_id);

-- Which teacher teaches which subject (many-to-many).
CREATE TABLE teacher_subjects (
    teacher_id uuid        NOT NULL REFERENCES teachers (id) ON DELETE CASCADE,
    subject_id uuid        NOT NULL REFERENCES subjects (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (teacher_id, subject_id)
);

-- The primary key already helps lookups by teacher_id (its first column).
-- This index helps lookups by subject_id.
CREATE INDEX teacher_subjects_subject_id_idx ON teacher_subjects (subject_id);

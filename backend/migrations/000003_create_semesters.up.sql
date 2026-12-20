CREATE TABLE semesters (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    program_id uuid        NOT NULL REFERENCES programs (id) ON DELETE RESTRICT,
    number     smallint    NOT NULL CHECK (number BETWEEN 1 AND 8),
    -- Batch year in Bikram Sambat (B.S.), for example 2078.
    batch_year smallint    NOT NULL CHECK (batch_year BETWEEN 2070 AND 2100),
    is_active  boolean     NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT semesters_program_number_batch_key UNIQUE (program_id, number, batch_year),
    -- Lets other tables point at (semester, program) together, so a row can
    -- never name a semester that belongs to a different program.
    CONSTRAINT semesters_id_program_key UNIQUE (id, program_id)
);

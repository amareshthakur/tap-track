CREATE TABLE departments (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    name       text        NOT NULL CHECK (length(name) BETWEEN 2 AND 100),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- One department per name, ignoring upper/lower case:
-- "Civil Engineering" and "civil engineering" count as the same name.
CREATE UNIQUE INDEX departments_name_key ON departments (lower(name));

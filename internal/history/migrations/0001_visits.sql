CREATE TABLE visits (
    host       TEXT    NOT NULL,
    path       TEXT    NOT NULL,
    count      INTEGER NOT NULL,
    last_visit INTEGER NOT NULL, -- milliseconds since 1970, UTC
    PRIMARY KEY (host, path)
) STRICT, WITHOUT ROWID;

CREATE INDEX visits_last ON visits (last_visit);

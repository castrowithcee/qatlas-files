-- Until now only folders were counted.
CREATE TABLE places (
    host       TEXT    NOT NULL,
    path       TEXT    NOT NULL,
    kind       TEXT    NOT NULL, -- folder, file or project
    tab        TEXT    NOT NULL, -- what showed the place last, empty for a folder
    count      INTEGER NOT NULL,
    last_visit INTEGER NOT NULL, -- milliseconds since 1970, UTC
    PRIMARY KEY (host, path, kind)
) STRICT, WITHOUT ROWID;

INSERT INTO places SELECT host, path, 'folder', '', count, last_visit FROM visits;

DROP TABLE visits;

CREATE INDEX places_last ON places (kind, last_visit);

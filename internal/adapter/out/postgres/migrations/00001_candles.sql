-- +goose Up
CREATE TABLE candles (
    symbol     text             NOT NULL,
    timeframe  text             NOT NULL,
    ts         timestamptz      NOT NULL,
    open       double precision NOT NULL,
    high       double precision NOT NULL,
    low        double precision NOT NULL,
    close      double precision NOT NULL,
    volume     double precision NOT NULL,
    source     text             NOT NULL,
    fetched_at timestamptz      NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol, timeframe, ts)
);

CREATE TABLE ingest_runs (
    id          bigserial   PRIMARY KEY,
    source      text        NOT NULL,
    symbol      text        NOT NULL,
    timeframe   text        NOT NULL,
    range_from  date        NOT NULL,
    range_to    date        NOT NULL,
    started_at  timestamptz NOT NULL,
    finished_at timestamptz NOT NULL,
    status      text        NOT NULL CHECK (status IN ('ok', 'error')),
    rows        integer     NOT NULL DEFAULT 0,
    error       text
);
CREATE INDEX ingest_runs_symbol_idx ON ingest_runs (symbol, timeframe, finished_at DESC);

-- +goose Down
DROP TABLE ingest_runs;
DROP TABLE candles;

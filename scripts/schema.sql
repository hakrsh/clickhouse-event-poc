CREATE DATABASE IF NOT EXISTS analytics;
USE analytics;

CREATE TABLE analytics.events (
    event_time DateTime64(3),
    event_date Date MATERIALIZED toDate(event_time),
    event_name LowCardinality(String),
    user_id UInt64,
    session_id String,
    properties Map(String, String)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_date)
ORDER BY (event_time, event_name, user_id);

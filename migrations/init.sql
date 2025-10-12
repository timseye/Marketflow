-- Initial database schema for marketflow
-- This file is automatically executed when PostgreSQL container starts

-- Price ticks table - temporary storage for real-time price data before aggregation
-- Used internally for collecting data over 1-minute intervals
CREATE TABLE IF NOT EXISTS price_ticks (
    id BIGSERIAL PRIMARY KEY,
    pair_name VARCHAR(20) NOT NULL,
    exchange VARCHAR(20) NOT NULL,
    price NUMERIC(20, 8) NOT NULL,
    volume NUMERIC(20, 8) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Market statistics table - stores aggregated market data as per project requirements
-- This table stores the required fields: pair_name, exchange, timestamp, average_price, min_price, max_price
CREATE TABLE IF NOT EXISTS market_stats (
    id BIGSERIAL PRIMARY KEY,
    pair_name VARCHAR(20) NOT NULL,
    exchange VARCHAR(20) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    average_price NUMERIC(20, 8) NOT NULL,
    min_price NUMERIC(20, 8) NOT NULL,
    max_price NUMERIC(20, 8) NOT NULL
);

-- Optimized indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_price_ticks_cleanup ON price_ticks(timestamp);
CREATE INDEX IF NOT EXISTS idx_price_ticks_aggregation ON price_ticks(pair_name, exchange, timestamp);
CREATE INDEX IF NOT EXISTS idx_market_stats_queries ON market_stats(pair_name, exchange, timestamp DESC);
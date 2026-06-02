CREATE TABLE urls (
    id         BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    short_code VARCHAR(20)  NULL,
    long_url   TEXT         NOT NULL,
    expires_at DATETIME,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT urls_short_code_unique
        UNIQUE (short_code),

    -- enforces alphanumeric-only at the database level
    CONSTRAINT urls_short_code_alphanumeric
        CHECK (short_code REGEXP '^[a-zA-Z0-9]+$')
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- used by the expiry cleanup job to find and purge stale rows efficiently
CREATE INDEX idx_urls_expires_at ON urls (expires_at);

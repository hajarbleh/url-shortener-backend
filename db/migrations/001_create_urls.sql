CREATE TABLE url_tab (
    id         BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    short_code VARCHAR(20)  NULL,
    long_url   TEXT         NOT NULL,
    expires_at DATETIME,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT urls_short_code_unique
        UNIQUE (short_code)

) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- used by the expiry cleanup job to find and purge stale rows efficiently
CREATE INDEX idx_urls_expires_at ON url_tab (expires_at);

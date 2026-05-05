-- +goose Up
CREATE TABLE users
(
    id         RAW(16)   DEFAULT SYS_GUID() PRIMARY KEY,
    name       VARCHAR2(100)                                   NOT NULL,
    email      VARCHAR2(255)                                   NOT NULL UNIQUE,
    password   VARCHAR2(255)                                   NOT NULL,
    created_at TIMESTAMP DEFAULT SYS_EXTRACT_UTC(SYSTIMESTAMP) NOT NULL,
    updated_at TIMESTAMP DEFAULT SYS_EXTRACT_UTC(SYSTIMESTAMP) NOT NULL
);

-- +goose Down
DROP TABLE users;


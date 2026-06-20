CREATE TABLE transactions (
    id              BIGSERIAL PRIMARY KEY,
    account_id      BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount          BIGINT NOT NULL CHECK (amount > 0),
    type            VARCHAR(20) NOT NULL CHECK (type IN ('deposit', 'withdraw', 'transfer')),
    from_account_id BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
    to_account_id   BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

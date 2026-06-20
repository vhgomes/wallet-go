CREATE INDEX idx_accounts_user_id          ON accounts(user_id);
CREATE INDEX idx_transactions_account_id   ON transactions(account_id);
CREATE INDEX idx_transactions_from_acc     ON transactions(from_account_id);
CREATE INDEX idx_transactions_to_acc       ON transactions(to_account_id);
CREATE INDEX idx_transactions_timestamp    ON transactions(timestamp);
CREATE INDEX idx_transactions_type         ON transactions(type);

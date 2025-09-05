CREATE TABLE wallet_transactions (
     id BIGSERIAL PRIMARY KEY,
     wallet_id BIGINT NOT NULL REFERENCES wallets(id),
     transaction_type int2 NOT NULL DEFAULT 1,
     amount BIGINT NOT NULL CHECK (amount > 0),
     status VARCHAR(100) NOT NULL DEFAULT 'PENDING',
     reference_type VARCHAR(100) NOT NULL,
     reference_id BIGINT NULL,
     tracking_number VARCHAR(255) NOT NULL UNIQUE,
     description TEXT DEFAULT '',
     release_at TIMESTAMPTZ,
     created_at TIMESTAMP DEFAULT now()
);

comment on wallet_transactions.transaction_type is '-1,1';
comment on wallet_transactions.status is 'PENDING,SUCCESS,FAILED';
comment on wallet_transactions.reference_type is 'WITHDRAW,INCREASE';
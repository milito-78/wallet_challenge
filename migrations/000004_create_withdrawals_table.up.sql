CREATE TABLE withdrawals (
     id BIGSERIAL PRIMARY KEY,--
     user_id BIGINT NOT NULL,--
     amount BIGINT NOT NULL CHECK (amount > 0),
     status VARCHAR(100) NOT NULL DEFAULT 'CREATED',
     attempt_count INT NOT NULL DEFAULT 0,
     bank_account VARCHAR(100) NOT NULL,
     tracking_number VARCHAR(255) NOT NULL UNIQUE,
     ref_number VARCHAR(255) NULL UNIQUE,
     bank_tracking_number VARCHAR(255) NULL UNIQUE,
     metadata JSON NULL,
     created_at TIMESTAMP DEFAULT now(),
     updated_at TIMESTAMP DEFAULT now()
);

comment on withdrawals.status is 'CREATED,PENDING,SUCCESS,FAILED,CANCELED';
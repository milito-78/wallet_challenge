CREATE TABLE wallet_events (
       id BIGINT AUTO_INCREMENT PRIMARY KEY,
       wallet_id BIGINT NOT NULL,
       event_type VARCHAR(100) NOT NULL,
       event_data JSON NOT NULL,
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
       FOREIGN KEY (wallet_id) REFERENCES wallets(id)
);
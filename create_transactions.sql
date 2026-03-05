CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payout_id UUID REFERENCES payouts(id) ON DELETE SET NULL,
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    transaction_type VARCHAR(20) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'initiated',
    provider VARCHAR(50),
    provider_reference VARCHAR(255),
    provider_response JSONB,
    idempotency_key VARCHAR(100) UNIQUE,
    retry_count INT DEFAULT 0,
    last_retry_at TIMESTAMP,
    completed_at TIMESTAMP,
    failure_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_transaction_type CHECK (transaction_type IN ('payout', 'refund', 'adjustment')),
    CONSTRAINT check_transaction_status CHECK (status IN ('initiated', 'pending', 'success', 'failed', 'reversed'))
);

CREATE INDEX idx_transactions_payout_id ON transactions(payout_id);
CREATE INDEX idx_transactions_student_id ON transactions(student_id);
CREATE INDEX idx_transactions_provider_reference ON transactions(provider_reference);
CREATE INDEX idx_transactions_status ON transactions(status);
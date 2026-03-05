CREATE TABLE IF NOT EXISTS payouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id UUID NOT NULL,
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    amount DECIMAL(10,2) NOT NULL,
    month INT NOT NULL,
    year INT NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    attendance_rate DECIMAL(5,2),
    eligible_days INT,
    present_days INT,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMP,
    processed_at TIMESTAMP,
    completed_at TIMESTAMP,
    failure_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_month CHECK (month BETWEEN 1 AND 12),
    CONSTRAINT check_payout_status CHECK (status IN ('pending', 'approved', 'processing', 'completed', 'failed', 'rejected', 'cancelled'))
);

CREATE INDEX idx_payouts_batch_id ON payouts(batch_id);
CREATE INDEX idx_payouts_student_id ON payouts(student_id);
CREATE INDEX idx_payouts_status ON payouts(status);
CREATE INDEX idx_payouts_month_year ON payouts(month, year);
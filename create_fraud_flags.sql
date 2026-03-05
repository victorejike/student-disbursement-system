CREATE TABLE IF NOT EXISTS fraud_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    payout_id UUID REFERENCES payouts(id) ON DELETE SET NULL,
    flag_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    description TEXT,
    evidence JSONB,
    detected_by VARCHAR(100),
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMP,
    resolution TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_fraud_severity CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    CONSTRAINT check_fraud_status CHECK (status IN ('pending', 'reviewed', 'resolved', 'false_positive'))
);

CREATE INDEX idx_fraud_flags_student_id ON fraud_flags(student_id);
CREATE INDEX idx_fraud_flags_status ON fraud_flags(status);
CREATE INDEX idx_fraud_flags_severity ON fraud_flags(severity);
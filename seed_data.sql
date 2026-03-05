-- Insert default admin user (password: Admin@123)
INSERT INTO users (id, email, password_hash, first_name, last_name, role) 
VALUES (
    gen_random_uuid(),
    'admin@studentdisbursement.com',
    '$2a$10$YourHashedPasswordHere', -- Replace with actual hash
    'System',
    'Admin',
    'admin'
);

-- Insert sample notification templates
INSERT INTO notification_templates (event_type, channel, subject, content, variables) VALUES
('payout.success', 'email', 'Payment Successful', 
 'Dear {{.FirstName}}, your payment of ₦{{.Amount}} has been processed successfully.',
 '["FirstName", "Amount"]'),
 
('payout.failed', 'email', 'Payment Failed', 
 'Dear {{.FirstName}}, your payment of ₦{{.Amount}} could not be processed. Reason: {{.Reason}}',
 '["FirstName", "Amount", "Reason"]'),
 
('attendance.reminder', 'email', 'Attendance Reminder',
 'Dear {{.FirstName}}, your attendance rate for this month is {{.Rate}}%. Please ensure you maintain at least 80% to qualify for payment.',
 '["FirstName", "Rate"]');
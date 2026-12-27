CREATE TABLE application_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    actor VARCHAR(20) NOT NULL DEFAULT 'USER',
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    note TEXT,
    occurred_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_events_application_id ON application_events(application_id);
CREATE INDEX idx_events_user_id ON application_events(user_id);
CREATE INDEX idx_events_occurred_at ON application_events(occurred_at);
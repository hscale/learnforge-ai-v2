-- Notification table for in-app notifications
CREATE TABLE IF NOT EXISTS metadata.notification (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    recipient_id UUID NOT NULL,
    type TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    link TEXT NOT NULL DEFAULT '',
    is_read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_notification_recipient
    ON metadata.notification (workspace_id, recipient_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notification_unread
    ON metadata.notification (workspace_id, recipient_id)
    WHERE is_read = false;

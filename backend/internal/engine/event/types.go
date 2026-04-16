package event

import (
	"github.com/google/uuid"
)

// EventType identifies the kind of event.
type EventType string

const (
	// Entity lifecycle events
	EntityCreated      EventType = "entity.created"
	EntityUpdated      EventType = "entity.updated"
	EntityDeleted      EventType = "entity.deleted"
	EntityRestored     EventType = "entity.restored"
	EntityFieldChanged EventType = "entity.field_changed"

	// Process lifecycle events
	ProcessStarted      EventType = "process.started"
	ProcessTransitioned EventType = "process.transitioned"
	ProcessCompleted    EventType = "process.completed"

	// Channel events (from channels-gateway)
	ChannelMessageReceived EventType = "channel.message_received"

	// Email module events (published by backend/internal/mail after persistence)
	EmailReceived      EventType = "email.received"
	EmailSent          EventType = "email.sent"
	EmailBounced       EventType = "email.bounced"
	EmailThreadStarted EventType = "email.thread_started"
	EmailFromVip       EventType = "email.from_vip"

	// LearnForge AI events
	LearnForgeJobStarted       EventType = "learnforge.jobStarted"
	LearnForgeOutlineGenerated EventType = "learnforge.outlineGenerated"
	LearnForgeReviewRequested  EventType = "learnforge.reviewRequested"
	LearnForgeCourseCompleted  EventType = "learnforge.courseCompleted"
	LearnForgeJobFailed        EventType = "learnforge.jobFailed"
)

// Event represents something that happened in the system.
type Event struct {
	Type        EventType
	WorkspaceID uuid.UUID
	ObjectName  string
	RecordID    uuid.UUID
	Data        map[string]interface{}
}

package event

import (
	"time"
	"github.com/google/uuid"
)

type DomainEvent interface {
	EventID() uuid.UUID
	EventType() string
	AggregateID() uuid.UUID
	OccurredOn() time.Time
	EventData() map[string]interface{}
}

type baseDomainEvent struct {
	eventID     uuid.UUID
	eventType   string
	aggregateID uuid.UUID
	occurredOn  time.Time
	eventData   map[string]interface{}
}

func newBaseDomainEvent(eventType string, aggregateID uuid.UUID, eventData map[string]interface{}) baseDomainEvent {
	return baseDomainEvent{
		eventID:     uuid.New(),
		eventType:   eventType,
		aggregateID: aggregateID,
		occurredOn:  time.Now(),
		eventData:   eventData,
	}
}

func (e baseDomainEvent) EventID() uuid.UUID {
	return e.eventID
}

func (e baseDomainEvent) EventType() string {
	return e.eventType
}

func (e baseDomainEvent) AggregateID() uuid.UUID {
	return e.aggregateID
}

func (e baseDomainEvent) OccurredOn() time.Time {
	return e.occurredOn
}

func (e baseDomainEvent) EventData() map[string]interface{} {
	return e.eventData
}
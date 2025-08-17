package storage

import (
	"time"

	"example.com/dau/internal/adapter/dto"
)

type Events struct {
	days map[time.Time]*EventsByDay
}

func NewEvents() *Events {
	return new(Events)
}

func (e *Events) UpdateDay(dayStart time.Time, event dto.EventRequest) {
	day, ok := e.days[dayStart]
	if !ok {
		day = NewEventsByDay()
	}

	day.Increase(event)
	e.days[dayStart] = day
}

func (e *Events) GetCountByAuthorID(dayStart time.Time, authorID int) int {
	day, ok := e.days[dayStart]
	if !ok {
		return 0
	}

	return day.GetCountByAuthorID(authorID)
}

package tyme

import (
	"fmt"
)

// AbstractFestival 节日抽象
type AbstractFestival struct {
	AbstractTyme
	// 序号
	index int
	// 日
	day DayUnit
	// 事件
	event Event
}

func (AbstractFestival) New(index int, event Event, day DayUnit) AbstractFestival {
	return AbstractFestival{
		index: index,
		event: event,
		day:   day,
	}
}

// GetDay 日
func (o AbstractFestival) GetDay() DayUnit {
	return o.day
}

// GetIndex 索引
func (o AbstractFestival) GetIndex() int {
	return o.index
}

func (o AbstractFestival) GetName() string {
	return o.event.name
}

func (o AbstractFestival) String() string {
	return fmt.Sprintf("%v %v", o.GetDay(), o.GetName())
}

func buildEvent(names []string, data string, index int) *Event {
	if index < 0 || index >= len(names) {
		return nil
	}
	start := index * 8
	e, _ := NewEvent(names[index], "@"+data[start:start+8])
	return e
}

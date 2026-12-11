package tyme

import (
	"fmt"
)

// SolarWeek 公历周
type SolarWeek struct {
	AbstractWeek
}

func (SolarWeek) Validate(year int, month int, index int, start int) error {
	err := WeekUnit{}.Validate(year, month, index, start)
	if err != nil {
		return err
	}
	m, err := SolarMonth{}.FromYm(year, month)
	if err != nil {
		return err
	}
	if index >= m.GetWeekCount(start) {
		return fmt.Errorf("illegal solar week index: %d in month: %v", index, m)
	}
	return nil
}

func (SolarWeek) FromYm(year int, month int, index int, start int) (*SolarWeek, error) {
	err := SolarWeek{}.Validate(year, month, index, start)
	if err != nil {
		return nil, err
	}
	return &SolarWeek{
		AbstractWeek: NewAbstractWeek(year, month, index, start),
	}, nil
}

// GetSolarMonth 公历月
func (o SolarWeek) GetSolarMonth() SolarMonth {
	m, _ := SolarMonth{}.FromYm(o.year, o.month)
	return *m
}

// GetIndexInYear 位于当年的索引(0-11)
func (o SolarWeek) GetIndexInYear() int {
	i := 0
	firstDay := o.GetFirstDay()
	// 今年第1周
	t, _ := SolarWeek{}.FromYm(o.year, 1, 0, o.start)
	w := *t
	for ; !w.GetFirstDay().Equals(firstDay); w = w.Next(1) {
		i += 1
	}
	return i
}

func (o SolarWeek) GetName() string {
	return WeekUnitNames[o.index]
}

// GetFirstDay 本周第1天
func (o SolarWeek) GetFirstDay() SolarDay {
	firstDay, _ := SolarDay{}.FromYmd(o.year, o.month, 1)
	return firstDay.Next(o.index*7 - o.IndexOf(firstDay.GetWeek().GetIndex()-o.start, 7))
}

func (o SolarWeek) String() string {
	return o.GetSolarMonth().String() + o.GetName()
}

func (o SolarWeek) Next(n int) SolarWeek {
	d := o.index + n
	m := o.GetSolarMonth()
	if n > 0 {
		weekCount := m.GetWeekCount(o.start)
		for d >= weekCount {
			d -= weekCount
			m = m.Next(1)
			if m.GetFirstDay().GetWeek().GetIndex() != o.start {
				d++
			}
			weekCount = m.GetWeekCount(o.start)
		}
	} else if n < 0 {
		for d < 0 {
			if m.GetFirstDay().GetWeek().GetIndex() != o.start {
				d--
			}
			m = m.Next(-1)
			d += m.GetWeekCount(o.start)
		}
	}
	next, _ := SolarWeek{}.FromYm(m.GetYear(), m.GetMonthValue(), d, o.start)
	return *next
}

// GetDays 本周公历日列表
func (o SolarWeek) GetDays() []SolarDay {
	var l []SolarDay
	d := o.GetFirstDay()
	l = append(l, d)
	for i := 1; i < 7; i++ {
		l = append(l, d.Next(i))
	}
	return l
}

func (o SolarWeek) Equals(target SolarWeek) bool {
	return o.GetFirstDay().Equals(target.GetFirstDay())
}

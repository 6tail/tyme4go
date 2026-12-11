package tyme

// AbstractWeek 抽象周
type AbstractWeek struct {
	WeekUnit
}

func NewAbstractWeek(year int, month int, index int, start int) AbstractWeek {
	return AbstractWeek{
		WeekUnit: WeekUnit{
			MonthUnit: MonthUnit{
				YearUnit: YearUnit{year: year},
				month:    month,
			},
			index: index,
			start: start,
		},
	}
}

func (o AbstractWeek) GetName() string {
	return WeekUnitNames[o.index]
}

func (o AbstractWeek) String() string {
	return o.GetName()
}

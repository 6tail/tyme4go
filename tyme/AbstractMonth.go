package tyme

// AbstractMonth 抽象月
type AbstractMonth struct {
	MonthUnit
}

func NewAbstractMonth(year int, month int) AbstractMonth {
	return AbstractMonth{
		MonthUnit: MonthUnit{
			YearUnit: YearUnit{year: year},
			month:    month,
		},
	}
}

// GetMonthValue 月，当月为闰月时，返回负数，如-2代表闰二月
func (o AbstractMonth) GetMonthValue() int {
	return o.month
}

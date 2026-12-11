package tyme

// AbstractLeapMonth 支持闰月的月份抽象
type AbstractLeapMonth struct {
	AbstractMonth
	leap bool
}

func NewAbstractLeapMonth(year int, month int) AbstractLeapMonth {
	m := month
	if m < 0 {
		m = -m
	}
	return AbstractLeapMonth{
		AbstractMonth: NewAbstractMonth(year, m),
		leap:          month < 0,
	}
}

// IsLeap 是否闰月
func (o AbstractLeapMonth) IsLeap() bool {
	return o.leap
}

func (o AbstractLeapMonth) GetMonthValue() int {
	if o.leap {
		return -o.month
	}
	return o.month
}

// GetMonthWithLeap 月，当月为闰月时，返回负数
//
// Deprecated: 请改用 GetMonthValue，二者行为一致。
func (o AbstractLeapMonth) GetMonthWithLeap() int {
	return o.GetMonthValue()
}

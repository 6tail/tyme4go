package tyme

import "fmt"

// AbstractYear 抽象年
type AbstractYear struct {
	YearUnit
}

func NewAbstractYear(year int) AbstractYear {
	return AbstractYear{YearUnit: YearUnit{year: year}}
}

// GetMonthCount 月数
func (o AbstractYear) GetMonthCount() int {
	return 12
}

// GetLeapMonth 闰月(1代表闰1月，0代表无闰月)
func (o AbstractYear) GetLeapMonth() int {
	return 0
}

func (o AbstractYear) GetName() string {
	return fmt.Sprintf("%d年", o.year)
}

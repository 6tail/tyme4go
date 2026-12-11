package tyme

// SecondUnit 秒
type SecondUnit struct {
	DayUnit

	// 时
	hour int
	// 分
	minute int
	// 秒
	second int
}

// GetHour 时
func (o SecondUnit) GetHour() int {
	return o.hour
}

// GetMinute 分
func (o SecondUnit) GetMinute() int {
	return o.minute
}

// GetSecond 秒
func (o SecondUnit) GetSecond() int {
	return o.second
}

func (SecondUnit) Validate(_ int, _ int, _ int, hour int, minute int, second int) error {
	if err := (AbstractCulture{}).ValidateRange(hour, 0, 23, "hour"); err != nil {
		return err
	}
	if err := (AbstractCulture{}).ValidateRange(minute, 0, 59, "minute"); err != nil {
		return err
	}
	return AbstractCulture{}.ValidateRange(second, 0, 59, "second")
}

// GetSecondsInDay 当天秒数
func (o SecondUnit) GetSecondsInDay() int {
	return o.hour*3600 + o.minute*60 + o.second
}

// GetCompareIndex 用于比较大小的索引
func (o SecondUnit) GetCompareIndex() int {
	return o.DayUnit.GetCompareIndex()*SecondPerDay + o.GetSecondsInDay()
}

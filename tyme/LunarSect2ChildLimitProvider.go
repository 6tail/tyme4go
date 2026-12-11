package tyme

import "math"

// LunarSect2ChildLimitProvider Lunar的流派2童限计算（按分钟数计算）
type LunarSect2ChildLimitProvider struct {
	AbstractChildLimitProvider
}

func (o LunarSect2ChildLimitProvider) compute(birthTime SolarTime, term SolarTerm) SecondUnit {
	minutes := int(math.Abs(float64(term.GetJulianDay().GetSolarTime().Subtract(birthTime)))) / 60
	year := minutes / 4320
	minutes %= 4320
	month := minutes / 360
	minutes %= 360
	day := minutes / 12
	minutes %= 12
	hour := minutes * 2
	return SecondUnit{
		DayUnit: DayUnit{
			MonthUnit: MonthUnit{
				YearUnit: YearUnit{year: year},
				month:    month,
			},
			day: day,
		},
		hour: hour,
	}
}

func (o LunarSect2ChildLimitProvider) GetInfo(birthTime SolarTime, term SolarTerm) ChildLimitInfo {
	t := o.compute(birthTime, term)
	return o.next(birthTime, t.GetYear(), t.GetMonth(), t.GetDay(), t.GetHour(), 0, 0)
}

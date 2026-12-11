package tyme

import (
	"fmt"
	"math"
)

// J2000 2000年儒略日数(2000-1-1 12:00:00 UTC)
const J2000 = 2451545

// JulianDay 儒略日
type JulianDay struct {
	AbstractTyme
	// 儒略日
	day float64
}

func (JulianDay) FromJulianDay(day float64) JulianDay {
	return JulianDay{
		day: day,
	}
}

func (JulianDay) FromYmdHms(year int, month int, day int, hour int, minute int, second int) JulianDay {
	y := year
	m := month
	d := float64(day) + ((float64(second)/60+float64(minute))/60+float64(hour))/24
	n := 0
	g := y*372+m*31+int(d) >= 588829
	if m <= 2 {
		m += 12
		y--
	}
	if g {
		n = int(float64(y) * 0.01)
		n = 2 - n + int(float64(n)*0.25)
	}
	return JulianDay{}.FromJulianDay(float64(int(365.25*float64(y+4716))) + float64(int(30.6001*float64(m+1))) + d + float64(n) - 1524.5)
}

// GetDay 儒略日
func (o JulianDay) GetDay() float64 {
	return o.day
}

func (o JulianDay) GetName() string {
	return fmt.Sprintf("%v", o.day)
}

func (o JulianDay) String() string {
	return o.GetName()
}

func (o JulianDay) Next(n int) JulianDay {
	return JulianDay{}.FromJulianDay(o.day + float64(n))
}

// GetSolarDay 公历日
func (o JulianDay) GetSolarDay() SolarDay {
	u := o.getSecondUnit(false)
	d, _ := SolarDay{}.FromYmd(u.GetYear(), u.GetMonth(), u.GetDay())
	return *d
}

// GetSolarTime 公历时刻
func (o JulianDay) GetSolarTime() SolarTime {
	u := o.getSecondUnit(true)
	if u.GetSecond() < 60 {
		t, _ := SolarTime{}.FromYmdHms(u.GetYear(), u.GetMonth(), u.GetDay(), u.GetHour(), u.GetMinute(), u.GetSecond())
		return *t
	}
	t, _ := SolarTime{}.FromYmdHms(u.GetYear(), u.GetMonth(), u.GetDay(), u.GetHour(), u.GetMinute(), u.GetSecond()-60)
	return t.Next(60)
}

func (o JulianDay) getSecondUnit(withTime bool) SecondUnit {
	d := int(o.day + 0.5)
	f := o.day + 0.5 - float64(d)

	if d >= 2299161 {
		c := int((float64(d) - 1867216.25) / 36524.25)
		d += 1 + c - (int)(float64(c)*0.25)
	}
	d += 1524
	y := int((float64(d) - 122.1) / 365.25)
	d -= int(365.25 * float64(y))
	m := int(float64(d) / 30.601)
	d -= int(30.601 * float64(m))
	if m > 13 {
		m -= 12
	} else {
		y -= 1
	}
	m -= 1
	y -= 4715
	hour := 0
	minute := 0
	second := 0
	if withTime {
		f *= 24
		hour = int(f)
		f -= float64(hour)
		f *= 60
		minute = int(f)
		f -= float64(minute)
		f *= 60
		second = int(math.Round(f))
	}
	return SecondUnit{
		DayUnit: DayUnit{
			MonthUnit: MonthUnit{
				YearUnit: YearUnit{year: y},
				month:    m,
			},
			day: d,
		},
		hour:   hour,
		minute: minute,
		second: second,
	}
}

// GetWeek 星期
func (o JulianDay) GetWeek() Week {
	return Week{}.FromIndex(int(o.day+0.5) + 7000001)
}

// Subtract 儒略日相减
func (o JulianDay) Subtract(target JulianDay) float64 {
	return o.day - target.GetDay()
}

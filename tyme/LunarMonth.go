package tyme

import (
	"fmt"
	"math"
	"strconv"
	"sync"
)

var LunarMonthNames = []string{"正月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}

var lunarMonthNewMoonCache = make(map[int]*[13]float64)
var lunarMonthNewMoonCacheMu sync.Mutex

// LunarMonth 农历月
type LunarMonth struct {
	AbstractLeapMonth
}

func (LunarMonth) Validate(year int, month int) error {
	if month == 0 || month > 12 || month < -12 {
		return fmt.Errorf("illegal lunar month: " + strconv.Itoa(month))
	}
	if month < 0 {
		y, err := LunarYear{}.FromYear(year)
		if err != nil {
			return err
		}
		if -month != y.GetLeapMonth() {
			return fmt.Errorf("illegal leap month %d in lunar year %d", -month, year)
		}
	}
	return nil
}

func (LunarMonth) FromYm(year int, month int) (*LunarMonth, error) {
	err := LunarMonth{}.Validate(year, month)
	if err != nil {
		return nil, err
	}
	m := month
	if m < 0 {
		m = -m
	}
	o := &LunarMonth{}
	o.AbstractLeapMonth = NewAbstractLeapMonth(year, month)
	return o, nil
}

func (o LunarMonth) GetWeekCount(start int) int {
	return (o.IndexOf(o.GetFirstDay().GetWeek().GetIndex()-start, 7) + o.GetDayCount() + 6) / 7
}

func (o LunarMonth) GetIndexInYear() int {
	index := o.month - 1
	if o.leap {
		return index + 1
	}
	leapMonth := o.GetLunarYear().GetLeapMonth()
	if leapMonth > 0 && o.month > leapMonth {
		index++
	}
	return index
}

func (o LunarMonth) String() string {
	return o.GetLunarYear().String() + o.GetName()
}

// GetLunarYear 农历年
func (o LunarMonth) GetLunarYear() LunarYear {
	y, _ := LunarYear{}.FromYear(o.year)
	return *y
}

func (o LunarMonth) getNewMoon() float64 {
	lunarMonthNewMoonCacheMu.Lock()
	defer lunarMonthNewMoonCacheMu.Unlock()
	m := o.GetIndexInYear()
	months, ok := lunarMonthNewMoonCache[o.year]
	if !ok {
		months = &[13]float64{}
		for i := range months {
			months[i] = math.NaN()
		}
		lunarMonthNewMoonCache[o.year] = months
	}
	if v := months[m]; !math.IsNaN(v) {
		return v
	}
	dongZhiJd := SolarTerm{}.FromIndex(o.year, 0).GetCursoryJulianDay()
	w := CalcShuo(dongZhiJd)
	if w > dongZhiJd {
		w -= 29.53
	}
	offset := 2
	if o.year > 8 && o.year < 24 {
		offset = 1
	} else if o.year != 239 && o.year != 240 {
		y, _ := LunarYear{}.FromYear(o.year - 1)
		if y.GetLeapMonth() > 10 {
			offset = 3
		}
	}
	v := w + 29.5306*float64(offset+m)
	months[m] = v
	return v
}

// GetDayCount 天数(大月30天，小月29天)
func (o LunarMonth) GetDayCount() int {
	w := o.getNewMoon()
	return int(CalcShuo(w+29.5306) - CalcShuo(w))
}

// GetSeason 农历季节
func (o LunarMonth) GetSeason() LunarSeason {
	return LunarSeason{}.FromIndex(o.month - 1)
}

// GetFirstJulianDay 初一的儒略日
func (o LunarMonth) GetFirstJulianDay() JulianDay {
	return JulianDay{}.FromJulianDay(J2000 + CalcShuo(o.getNewMoon()))
}

func (o LunarMonth) GetName() string {
	s := LunarMonthNames[o.month-1]
	if o.leap {
		return "闰" + s
	}
	return s
}

func (o LunarMonth) Next(n int) LunarMonth {
	if n == 0 {
		m, _ := LunarMonth{}.FromYm(o.year, o.GetMonthValue())
		return *m
	}
	y := o.GetLunarYear()
	m := o.month + n
	if o.leap {
		m = o.month + 1 + n
	} else if y.GetLeapMonth() > 0 && o.month > y.GetLeapMonth() {
		m++
	}
	if n > 0 {
		for m > y.GetMonthCount() {
			m -= y.GetMonthCount()
			nextYear, err := LunarYear{}.FromYear(y.GetYear() + 1)
			if err != nil {
				break
			}
			y = *nextYear
		}
	} else {
		for m <= 0 {
			nextYear, err := LunarYear{}.FromYear(y.GetYear() - 1)
			if err != nil {
				break
			}
			y = *nextYear
			m += y.GetMonthCount()
		}
	}
	leap := false
	if y.GetLeapMonth() > 0 {
		if m == y.GetLeapMonth()+1 {
			leap = true
		}
		if m > y.GetLeapMonth() {
			m--
		}
	}
	if leap {
		m = -m
	}
	month, _ := LunarMonth{}.FromYm(y.GetYear(), m)
	return *month
}

// GetDays 本月的农历日列表
func (o LunarMonth) GetDays() []LunarDay {
	var l []LunarDay
	size := o.GetDayCount()
	m := o.GetMonthValue()
	for i := 0; i < size; i++ {
		d, _ := LunarDay{}.FromYmd(o.year, m, i+1)
		l = append(l, *d)
	}
	return l
}

// GetFirstDay 初一
func (o LunarMonth) GetFirstDay() LunarDay {
	d, _ := LunarDay{}.FromYmd(o.year, o.GetMonthValue(), 1)
	return *d
}

// GetWeeks 本月的农历周列表
func (o LunarMonth) GetWeeks(start int) []LunarWeek {
	var l []LunarWeek
	size := o.GetWeekCount(start)
	m := o.GetMonthValue()
	for i := 0; i < size; i++ {
		w, _ := LunarWeek{}.FromYm(o.year, m, i, start)
		l = append(l, *w)
	}
	return l
}

// GetSixtyCycle 干支
func (o LunarMonth) GetSixtyCycle() SixtyCycle {
	return SixtyCycle{}.FromIndex(o.year*12 + o.month - 47)
}

// GetNineStar 九星
func (o LunarMonth) GetNineStar() NineStar {
	index := o.GetSixtyCycle().GetEarthBranch().GetIndex()
	if index < 2 {
		index += 3
	}
	return NineStar{}.FromIndex(27 - o.GetLunarYear().GetSixtyCycle().GetEarthBranch().GetIndex()%3*3 - index)
}

// GetJupiterDirection 太岁方位
func (o LunarMonth) GetJupiterDirection() Direction {
	return Direction{}.MonthJupiter(o.GetSixtyCycle())
}

// GetFetus 逐月胎神
func (o LunarMonth) GetFetus() FetusMonth {
	return *FetusMonth{}.FromLunarMonth(o)
}

// GetMinorRen 小六壬
func (o LunarMonth) GetMinorRen() MinorRen {
	return MinorRen{}.FromIndex((o.month - 1) % 6)
}

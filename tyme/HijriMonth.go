package tyme

var HijriMonthNames = []string{"穆哈兰姆月", "色法尔月", "赖比尔·敖外鲁月", "赖比尔·阿色尼月", "主马达·敖外鲁月", "主马达·阿色尼月", "赖哲卜月", "舍尔邦月", "赖买丹月", "闪瓦鲁月", "都尔喀尔德月", "都尔黑哲月"}

// HijriMonth 回历月
type HijriMonth struct {
	AbstractMonth
}

func (HijriMonth) Validate(year int, month int) error {
	if err := (AbstractCulture{}).ValidateRange(month, 1, 12, "hijri month"); err != nil {
		return err
	}
	return HijriYear{}.Validate(year)
}

func (HijriMonth) FromYm(year int, month int) (*HijriMonth, error) {
	err := HijriMonth{}.Validate(year, month)
	if err != nil {
		return nil, err
	}
	return &HijriMonth{
		AbstractMonth: NewAbstractMonth(year, month),
	}, nil
}

func (o HijriMonth) GetWeekCount(start int) int {
	return (o.IndexOf(o.GetFirstDay().GetWeek().GetIndex()-start, 7) + o.GetDayCount() + 6) / 7
}

func (o HijriMonth) String() string {
	return o.GetHijriYear().String() + o.GetName()
}

// GetHijriYear 回历年
func (o HijriMonth) GetHijriYear() HijriYear {
	y, _ := HijriYear{}.FromYear(o.year)
	return *y
}

// GetDayCount 天数（单数月30天，双数月29天，闰年第12月30天)
func (o HijriMonth) GetDayCount() int {
	d := 30
	if o.month%2 == 0 {
		d = 29
	}
	if o.month == 12 && o.GetHijriYear().IsLeap() {
		d++
	}
	return d
}

// GetIndexInYear 位于当年的索引(0-11)
func (o HijriMonth) GetIndexInYear() int {
	return o.month - 1
}

func (o HijriMonth) GetName() string {
	return HijriMonthNames[o.GetIndexInYear()]
}

func (o HijriMonth) Next(n int) HijriMonth {
	i := o.month - 1 + n
	m, _ := HijriMonth{}.FromYm((o.year*12+i)/12, o.IndexOf(i, 12)+1)
	return *m
}

// GetDays 本月回历日列表
func (o HijriMonth) GetDays() []HijriDay {
	var l []HijriDay
	size := o.GetDayCount()
	for i := 1; i <= size; i++ {
		d, _ := HijriDay{}.FromYmd(o.year, o.month, i)
		l = append(l, *d)
	}
	return l
}

// GetFirstDay 本月第1天
func (o HijriMonth) GetFirstDay() HijriDay {
	d, _ := HijriDay{}.FromYmd(o.year, o.month, 1)
	return *d
}

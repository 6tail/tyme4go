package tyme

import (
	"fmt"
	"strconv"
)

// RabByungYear 藏历年(公历1027年为藏历元年，第一饶迥火兔年）
type RabByungYear struct {
	AbstractTraditionalYear
}

func (RabByungYear) Validate(year int) error {
	return AbstractCulture{}.ValidateRange(year, 1027, 9999, "rab-byung year")
}

func NewRabByungYear(rabByungIndex int, elementIndex int, zodiacIndex int) (*RabByungYear, error) {
	if rabByungIndex < 0 || rabByungIndex > 150 {
		return nil, fmt.Errorf("illegal rab-byung index: " + strconv.Itoa(rabByungIndex))
	}
	if elementIndex < 0 || elementIndex >= len(ElementNames) {
		return nil, fmt.Errorf("illegal element index: " + strconv.Itoa(elementIndex))
	}
	if zodiacIndex < 0 || zodiacIndex >= len(ZodiacNames) {
		return nil, fmt.Errorf("illegal zodiac index: " + strconv.Itoa(zodiacIndex))
	}
	sixtyCycle := SixtyCycle{}.FromIndex(6*(elementIndex*2+zodiacIndex%2) - 5*zodiacIndex)
	return RabByungYear{}.FromYear(1024 + rabByungIndex*60 + sixtyCycle.GetIndex())
}

func (RabByungYear) FromSixtyCycle(rabByungIndex int, sixtyCycle SixtyCycle) (*RabByungYear, error) {
	return RabByungYear{}.FromYear(1024 + rabByungIndex*60 + sixtyCycle.GetIndex())
}

func (RabByungYear) FromElementZodiac(rabByungIndex int, element RabByungElement, zodiac Zodiac) (*RabByungYear, error) {
	sixtyCycle := SixtyCycle{}.FromIndex(6*(element.GetIndex()*2+zodiac.GetIndex()%2) - 5*zodiac.GetIndex())
	return RabByungYear{}.FromSixtyCycle(rabByungIndex, sixtyCycle)
}

func (RabByungYear) FromYear(year int) (*RabByungYear, error) {
	err := RabByungYear{}.Validate(year)
	if err != nil {
		return nil, err
	}
	y := &RabByungYear{}
	y.AbstractTraditionalYear = AbstractTraditionalYear{AbstractYear: NewAbstractYear(year)}
	return y, nil
}

func (y RabByungYear) GetRabByungIndex() int {
	return (y.year - 1024) / 60
}

func (y RabByungYear) GetZodiac() Zodiac {
	return y.GetSixtyCycle().GetEarthBranch().GetZodiac()
}

func (y RabByungYear) GetElement() RabByungElement {
	return RabByungElement{}.FromIndex(y.GetSixtyCycle().GetHeavenStem().GetElement().GetIndex())
}

func (y RabByungYear) GetName() string {
	n := y.GetRabByungIndex() + 1
	d := []rune("零一二三四五六七八九")
	s := ""
	if n > 99 {
		s = string(d[n/100]) + "百"
	}
	n %= 100
	var t string
	switch {
	case n == 0:
		t = s
	case n < 10:
		t = s + string(d[n])
		if s != "" {
			t = s + "零" + string(d[n])
		}
	case n < 20:
		t = s + "十" + string(d[n%10])
		if s != "" {
			t = s + "一十" + string(d[n%10])
		}
		if n%10 == 0 {
			t = s + "十"
			if s != "" {
				t = s + "一十"
			}
		}
	default:
		t = s + string(d[n/10]) + "十"
		if n%10 > 0 {
			t += string(d[n%10])
		}
	}
	return fmt.Sprintf("第%s饶迥%s%s年", t, y.GetElement().GetName(), y.GetZodiac().GetName())
}

func (y RabByungYear) String() string {
	return y.GetName()
}

func (y RabByungYear) Next(n int) (*RabByungYear, error) {
	year, err := RabByungYear{}.FromYear(y.GetYear() + n)
	if err != nil {
		return nil, err
	}
	return year, nil
}

func (y RabByungYear) GetMonthCount() int {
	if y.GetLeapMonth() < 1 {
		return 12
	}
	return 13
}

func (y RabByungYear) GetLeapMonth() int {
	n := 1
	m := 4
	t := 1
	currentYear := y.year
	for n < currentYear {
		i := m + 31 + t
		n += 2
		m = i - 23
		if i > 35 {
			n += 1
			m -= 12
		}
		t = 1 - t
	}
	if n == currentYear {
		return m
	}
	return 0
}

func (y RabByungYear) GetSolarYear() SolarYear {
	year, _ := SolarYear{}.FromYear(y.GetYear())
	return *year
}

func (y RabByungYear) GetFirstMonth() RabByungMonth {
	m, _ := NewRabByungMonth(y.GetYear(), 1)
	return *m
}

func (y RabByungYear) GetMonths() []RabByungMonth {
	var l []RabByungMonth
	leapMonth := y.GetLeapMonth()
	for i := 1; i < 13; i++ {
		m, _ := NewRabByungMonth(y.year, i)
		l = append(l, *m)
		if i == leapMonth {
			leap, _ := NewRabByungMonth(y.year, -i)
			l = append(l, *leap)
		}
	}
	return l
}

func (y RabByungYear) Equals(target RabByungYear) bool {
	return y.String() == target.String()
}

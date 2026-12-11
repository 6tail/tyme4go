package tyme

import (
	"fmt"
)

// SixtyCycleYear 干支年
type SixtyCycleYear struct {
	AbstractTraditionalYear
}

func (SixtyCycleYear) FromYear(year int) (*SixtyCycleYear, error) {
	if err := (AbstractCulture{}).ValidateRange(year, -1, 9999, "sixty cycle year"); err != nil {
		return nil, err
	}
	return &SixtyCycleYear{
		AbstractTraditionalYear: AbstractTraditionalYear{AbstractYear: NewAbstractYear(year)},
	}, nil
}

// GetName 名称
func (o SixtyCycleYear) GetName() string {
	return fmt.Sprintf("%s年", o.GetSixtyCycle())
}

func (o SixtyCycleYear) String() string {
	return o.GetName()
}

func (o SixtyCycleYear) Next(n int) SixtyCycleYear {
	y, _ := SixtyCycleYear{}.FromYear(o.year + n)
	return *y
}

// GetFirstMonth 首月（五虎遁：甲己之年丙作首，乙庚之岁戊为头，丙辛必定寻庚起，丁壬壬位顺行流，若问戊癸何方发，甲寅之上好追求。）
func (o SixtyCycleYear) GetFirstMonth() SixtyCycleMonth {
	return SixtyCycleMonth{}.New(o, SixtyCycle{}.FromIndex(o.year*12-46))
}

// GetMonths 干支月列表
func (o SixtyCycleYear) GetMonths() []SixtyCycleMonth {
	var l []SixtyCycleMonth
	m := o.GetFirstMonth()
	l = append(l, m)
	for i := 1; i < 12; i++ {
		l = append(l, m.Next(i))
	}
	return l
}

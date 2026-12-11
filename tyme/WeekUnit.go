package tyme

// WeekUnitNames 周名称
var WeekUnitNames = []string{"第一周", "第二周", "第三周", "第四周", "第五周", "第六周"}

// WeekUnit 周
type WeekUnit struct {
	MonthUnit

	// 索引，0-5
	index int
	// 起始星期，1234560分别代表星期一至星期天
	start int
}

// GetIndex 索引，0-5
func (o WeekUnit) GetIndex() int {
	return o.index
}

// GetStart 起始星期
func (o WeekUnit) GetStart() Week {
	return Week{}.FromIndex(o.start)
}

func (WeekUnit) Validate(_ int, _ int, index int, start int) error {
	if err := (AbstractCulture{}).ValidateRange(index, 0, 5, "week index"); err != nil {
		return err
	}
	return AbstractCulture{}.ValidateRange(start, 0, 6, "week start")
}

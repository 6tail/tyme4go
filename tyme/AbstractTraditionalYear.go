package tyme

// AbstractTraditionalYear 传统年抽象
type AbstractTraditionalYear struct {
	AbstractYear
}

// GetSixtyCycle 干支
func (o AbstractTraditionalYear) GetSixtyCycle() SixtyCycle {
	return SixtyCycle{}.FromIndex(o.year - 4)
}

// GetTwenty 运
func (o AbstractTraditionalYear) GetTwenty() Twenty {
	return Twenty{}.FromIndex(o.FloorDiv(o.year-1864, 20))
}

// GetNineStar 九星
func (o AbstractTraditionalYear) GetNineStar() NineStar {
	return NineStar{}.FromIndex(63 + o.GetTwenty().GetSixty().GetIndex()*3 - o.GetSixtyCycle().GetIndex())
}

// GetJupiterDirection 太岁方位
func (o AbstractTraditionalYear) GetJupiterDirection() Direction {
	return Direction{}.FromIndex([]int{0, 7, 7, 2, 3, 3, 8, 1, 1, 6, 0, 0}[o.GetSixtyCycle().GetEarthBranch().GetIndex()])
}

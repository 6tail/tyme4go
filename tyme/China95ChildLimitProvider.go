package tyme

// China95ChildLimitProvider 元亨利贞的童限计算
type China95ChildLimitProvider struct {
	LunarSect2ChildLimitProvider
}

func (o China95ChildLimitProvider) GetInfo(birthTime SolarTime, term SolarTerm) ChildLimitInfo {
	t := o.compute(birthTime, term)
	return o.next(birthTime, t.GetYear(), t.GetMonth(), t.GetDay(), 0, 0, 0)
}

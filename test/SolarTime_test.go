package test

import (
	"testing"

	"github.com/6tail/tyme4go/tyme"
)

// TestSolarTime0 公历时刻测试
func TestSolarTime0(t *testing.T) {
	time, _ := tyme.SolarTime{}.FromYmdHms(2023, 1, 1, 13, 5, 20)
	excepted := "13:05:20"
	got := time.GetName()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}

	excepted = "13:04:59"
	got = time.Next(-21).GetName()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}

	excepted = "13:03:59"
	got = time.Next(-81).GetName()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

// TestSolarTimeTermOnPreviousDay 交节精确时刻在历日前一天晚上时，交节后仍应返回新节气
func TestSolarTimeTermOnPreviousDay(t *testing.T) {
	time, _ := tyme.SolarTime{}.FromYmdHms(1883, 10, 8, 23, 30, 0)
	if got := time.GetTerm().GetName(); got != "寒露" {
		t.Errorf("excepted: %v, got: %v", "寒露", got)
	}
	if got := time.GetLunarHour().GetEightChar().GetMonth().GetName(); got != "壬戌" {
		t.Errorf("excepted: %v, got: %v", "壬戌", got)
	}
}


package main

import (
	"fmt"
	"math"
)

// ARA 1508 Vacation Pay Planner — vacation pay (with the constitutional
// one-third), sold days (abono) and proportional thirteenth salary.
// Local, deterministic, zero dependencies.
// Educational planning tool: not legal advice, does not replace a lawyer
// or an accountant.

type Input struct {
	MonthlySalary   float64 `json:"monthlySalary"`
	AverageExtras   float64 `json:"averageExtras"`
	MonthsWorked    float64 `json:"monthsWorked"`
	VacationDays    float64 `json:"vacationDays"`
	SellDays        float64 `json:"sellDays"`
	ReferenceDate   string  `json:"referenceDate"`
}

type Row struct {
	Component string  `json:"component"`
	Basis     float64 `json:"basis"`
	Value     float64 `json:"value"`
}

type Result struct {
	BasePay        float64  `json:"basePay"`
	DailyRate      float64  `json:"dailyRate"`
	VacationPay    float64  `json:"vacationPay"`
	OneThird       float64  `json:"oneThird"`
	SoldDaysPay    float64  `json:"soldDaysPay"`
	Thirteenth     float64  `json:"thirteenth"`
	Total          float64  `json:"total"`
	RestDays       float64  `json:"restDays"`
	Flags          []string `json:"flags"`
	Rows           []Row    `json:"rows"`
}

func r2(v float64) float64 { return math.Round(v*100) / 100 }

func Analyze(in Input) (Result, error) {
	if in.MonthlySalary <= 0 {
		return Result{}, fmt.Errorf("monthlySalary must be > 0")
	}
	if in.AverageExtras < 0 || in.MonthsWorked < 0 {
		return Result{}, fmt.Errorf("averageExtras and monthsWorked must be >= 0")
	}
	if in.VacationDays < 0 || in.VacationDays > 30 {
		return Result{}, fmt.Errorf("vacationDays must be between 0 and 30")
	}
	if in.SellDays < 0 || in.SellDays > 10 {
		return Result{}, fmt.Errorf("sellDays must be between 0 and 10 (at most one third)")
	}
	if in.VacationDays+in.SellDays > 30 {
		return Result{}, fmt.Errorf("vacationDays + sellDays cannot exceed 30")
	}
	base := in.MonthlySalary + in.AverageExtras
	daily := base / 30
	vacation := daily * in.VacationDays
	third := vacation / 3
	sold := daily*in.SellDays + (daily*in.SellDays)/3
	months := math.Min(in.MonthsWorked, 12)
	thirteenth := base * months / 12
	total := vacation + third + sold + thirteenth
	flags := []string{}
	if in.VacationDays == 30 {
		flags = append(flags, "full_vacation")
	}
	if in.SellDays == 10 {
		flags = append(flags, "sell_max")
	}
	if in.AverageExtras > 0 {
		flags = append(flags, "extras_included")
	}
	if in.MonthsWorked >= 12 {
		flags = append(flags, "full_thirteenth")
	}
	if len(flags) == 0 {
		flags = append(flags, "partial_plan")
	}
	return Result{
		BasePay: r2(base), DailyRate: r2(daily), VacationPay: r2(vacation),
		OneThird: r2(third), SoldDaysPay: r2(sold), Thirteenth: r2(thirteenth),
		Total: r2(total), RestDays: in.VacationDays, Flags: flags,
		Rows: []Row{
			{Component: "vacation", Basis: in.VacationDays, Value: r2(vacation)},
			{Component: "one_third", Basis: in.VacationDays, Value: r2(third)},
			{Component: "sold_days", Basis: in.SellDays, Value: r2(sold)},
			{Component: "thirteenth", Basis: months, Value: r2(thirteenth)},
		},
	}, nil
}

func DemoInput() Input {
	return Input{MonthlySalary: 3600, AverageExtras: 300, MonthsWorked: 12,
		VacationDays: 20, SellDays: 10, ReferenceDate: "2026-12-18"}
}

func Demo() Result {
	r, _ := Analyze(DemoInput())
	return r
}

func GraficoSeries() []Serie {
	d := Demo()
	series := make([]Serie, 0, len(d.Rows))
	for _, row := range d.Rows {
		series = append(series, Serie{Label: row.Component, Value: row.Value})
	}
	return series
}

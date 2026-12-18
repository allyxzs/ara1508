
package main

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestDemoExactAndDeterministic(t *testing.T) {
	d := Demo() // base 3900, daily 130
	if d.BasePay != 3900 || d.DailyRate != 130 {
		t.Fatalf("base/daily: %+v", d)
	}
	if d.VacationPay != 2600 {
		t.Fatalf("vacation: %v", d.VacationPay)
	}
	if d.OneThird != 866.67 {
		t.Fatalf("one third: %v", d.OneThird)
	}
	if d.SoldDaysPay != 1733.33 {
		t.Fatalf("sold: %v", d.SoldDaysPay)
	}
	if d.Thirteenth != 3900 || d.RestDays != 20 {
		t.Fatalf("thirteenth/rest: %+v", d)
	}
	again, _ := json.Marshal(Demo())
	first, _ := json.Marshal(d)
	if string(again) != string(first) {
		t.Fatal("demo not deterministic")
	}
}

func TestFullVacationNoSell(t *testing.T) {
	r, err := Analyze(Input{MonthlySalary: 3000, MonthsWorked: 6, VacationDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if r.VacationPay != 3000 || r.OneThird != 1000 || r.Thirteenth != 1500 {
		t.Fatalf("%+v", r)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Analyze(Input{MonthlySalary: 0}); err == nil {
		t.Fatal("salary")
	}
	if _, err := Analyze(Input{MonthlySalary: 100, VacationDays: 25, SellDays: 10}); err == nil {
		t.Fatal("days over 30")
	}
	if _, err := Analyze(Input{MonthlySalary: 100, SellDays: 11}); err == nil {
		t.Fatal("sell over 10")
	}
}

func TestChartAndPost(t *testing.T) {
	if len(GraficoSeries()) != 4 {
		t.Fatal("series")
	}
	status, body, _ := handle("POST", "/api/plan", []byte(`{"monthlySalary":3000,"vacationDays":30,"monthsWorked":12}`))
	if status != 200 || !strings.Contains(body, "\"total\":7000") {
		t.Fatalf("post: %d %s", status, body)
	}
	if status, _, _ := handle("POST", "/api/plan", []byte("oops")); status != 400 {
		t.Fatal("bad json must be 400")
	}
}

func i18nDict(t *testing.T) map[string]map[string]string {
	t.Helper()
	start := strings.Index(pagina, "/*I18N*/")
	end := strings.Index(pagina, "/*\\/I18N*/")
	if start < 0 || end < 0 {
		t.Fatal("i18n dictionary not embedded")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(pagina[start+8:end]), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestI18nThreeLanguagesSameKeys(t *testing.T) {
	d := i18nDict(t)
	keys := func(lang string) []string {
		var ks []string
		for k := range d[lang] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en := keys("en")
	if len(en) < 20 {
		t.Fatalf("too few keys: %d", len(en))
	}
	for _, lang := range []string{"pt", "es"} {
		got := keys(lang)
		if strings.Join(got, ",") != strings.Join(en, ",") {
			t.Fatalf("%s keys differ from en", lang)
		}
	}
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(pagina, "data-lang=\""+l+"\"") {
			t.Fatalf("missing selector %s", l)
		}
	}
	if !strings.Contains(pagina, "localStorage") || !strings.Contains(pagina, "||\"en\"") {
		t.Fatal("saved preference / english default missing")
	}
	if !strings.Contains(d["en"]["disclaimer"], "not legal advice") ||
		!strings.Contains(d["pt"]["disclaimer"], "não substitui advogado") ||
		!strings.Contains(d["es"]["disclaimer"], "no sustituye a un abogado") {
		t.Fatal("disclaimer missing in some language")
	}
}

func TestReadmesTrilingual(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "not legal advice"} {
		if !strings.Contains(string(en), want) {
			t.Fatalf("README.md missing %s", want)
		}
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(pt), "não substitui advogado") {
		t.Fatal("pt disclaimer missing")
	}
	if !strings.Contains(string(es), "no sustituye a un abogado") {
		t.Fatal("es disclaimer missing")
	}
}

func TestHealthAndDemoEndpoints(t *testing.T) {
	status, body, _ := handle("GET", "/api/health", nil)
	if status != 200 || !strings.Contains(body, "\"agente\":\"ara1508\"") {
		t.Fatalf("health: %d %s", status, body)
	}
	if status, _, _ := handle("GET", "/api/demo", nil); status != 200 {
		t.Fatal("demo endpoint")
	}
	if status, _, _ := handle("GET", "/nope", nil); status != 404 {
		t.Fatal("404 expected")
	}
}


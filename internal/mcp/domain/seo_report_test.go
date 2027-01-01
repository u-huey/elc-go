package domain

import (
	"strings"
	"testing"
)

const validReport = `{"measured_on":"2027-01-01",
 "geo":[{"engine":"chatgpt","kind":"info","hit":1,"measured":21,"asked":21}],
 "gsc":{"from":"2026-10-01","to":"2026-12-31",
        "cluster":{"clicks":199,"impressions":1200,"position":24.2},
        "service":null}}`

func TestParseSEOReportAccepts(t *testing.T) {
	for name, raw := range map[string]string{
		"adr example":      validReport,
		"nothing measured": `{"measured_on":"2027-01-01","geo":null,"gsc":null}`,
		"null metric":      strings.Replace(validReport, `"clicks":199`, `"clicks":null`, 1),
	} {
		report, err := ParseSEOReport([]byte(raw))
		if err != nil || report.MeasuredOn != "2027-01-01" {
			t.Errorf("%s: got %q, %v", name, report.MeasuredOn, err)
		}
	}
}

func TestParseSEOReportRejects(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(validReport, old, new, 1) }
	for name, raw := range map[string]string{
		"not json":       `x`,
		"trailing data":  validReport + `{}`,
		"too large":      validReport + strings.Repeat(" ", MaxSEOReportBytes),
		"unknown key":    replace(`"hit":1`, `"hit":1,"email":"a@b.c"`),
		"wrong key case": replace(`"measured_on"`, `"Measured_On"`),
		"missing key": replace(`,
        "service":null`, ``),
		"null count":       replace(`"hit":1`, `"hit":null`),
		"bad date":         replace(`2027-01-01`, `2027-02-30`),
		"unknown engine":   replace(`chatgpt`, `bing`),
		"unknown kind":     replace(`info`, `other`),
		"hit > measured":   replace(`"hit":1`, `"hit":22`),
		"measured > asked": replace(`"asked":21`, `"asked":20`),
		"negative":         replace(`"hit":1`, `"hit":-1`),
		"duplicate row":    replace(`"asked":21}`, `"asked":21},{"engine":"chatgpt","kind":"info","hit":0,"measured":0,"asked":0}`),
		"string metric":    replace(`199`, `"199"`),
		"negative metric":  replace(`24.2`, `-1`),
		"from after to":    replace(`2026-10-01`, `2027-10-01`),
	} {
		if _, err := ParseSEOReport([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

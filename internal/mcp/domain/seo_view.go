package domain

import "encoding/json"

const NotMeasured = "không đo được"

type SEOView struct {
	MeasuredOn string       `json:"measured_on"`
	Geo        any          `json:"geo"`
	GSC        *gscViewPart `json:"gsc,omitempty"`
	NoGSC      string       `json:"gsc_status,omitempty"`
}

type geoView struct {
	Engine   string `json:"engine"`
	Kind     string `json:"kind"`
	Hit      any    `json:"hit"`
	Measured int    `json:"measured"`
	Asked    int    `json:"asked"`
}

type gscViewPart struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Cluster any    `json:"cluster"`
	Service any    `json:"service"`
}

func ViewSEOReport(report SEOReport) (SEOView, error) {
	var doc seoDocument
	if err := json.Unmarshal(report.Data, &doc); err != nil {
		return SEOView{}, err
	}
	view := SEOView{MeasuredOn: report.MeasuredOn, Geo: NotMeasured}
	if len(doc.Geo) > 0 {
		view.Geo = viewGeo(doc.Geo)
	}
	if doc.GSC == nil {
		view.NoGSC = NotMeasured
		return view, nil
	}
	view.GSC = &gscViewPart{
		From: doc.GSC.From, To: doc.GSC.To,
		Cluster: viewTotals(doc.GSC.Cluster), Service: viewTotals(doc.GSC.Service),
	}
	return view, nil
}

func viewGeo(rows []geoRow) []geoView {
	views := make([]geoView, len(rows))
	for i, row := range rows {
		views[i] = geoView{Engine: row.Engine, Kind: row.Kind, Hit: row.Hit, Measured: row.Measured, Asked: row.Asked}
		if row.Measured == 0 {
			views[i].Hit = NotMeasured
		}
	}
	return views
}

func viewTotals(totals *gscTotals) any {
	if totals == nil {
		return NotMeasured
	}
	return map[string]any{
		"clicks":      measured(totals.Clicks),
		"impressions": measured(totals.Impressions),
		"position":    measured(totals.Position),
	}
}

func measured[T int | float64](value *T) any {
	if value == nil {
		return NotMeasured
	}
	return *value
}

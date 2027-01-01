package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"
)

const MaxSEOReportBytes = 64 << 10

type SEOReport struct {
	MeasuredOn string
	Data       []byte
}

type seoDocument struct {
	MeasuredOn string    `json:"measured_on"`
	Geo        []geoRow  `json:"geo"`
	GSC        *gscRange `json:"gsc"`
}

type geoRow struct {
	Engine   string `json:"engine"`
	Kind     string `json:"kind"`
	Hit      int    `json:"hit"`
	Measured int    `json:"measured"`
	Asked    int    `json:"asked"`
}

type gscRange struct {
	From    string     `json:"from"`
	To      string     `json:"to"`
	Cluster *gscTotals `json:"cluster"`
	Service *gscTotals `json:"service"`
}

type gscTotals struct {
	Clicks      *int     `json:"clicks"`
	Impressions *int     `json:"impressions"`
	Position    *float64 `json:"position"`
}

func ParseSEOReport(raw []byte) (SEOReport, error) {
	doc, data, err := decodeExact(raw)
	if err == nil {
		err = doc.validate()
	}
	if err != nil {
		return SEOReport{}, fmt.Errorf("invalid seo report: %w", err)
	}
	return SEOReport{MeasuredOn: doc.MeasuredOn, Data: data}, nil
}

func decodeExact(raw []byte) (seoDocument, []byte, error) {
	var doc seoDocument
	if len(raw) > MaxSEOReportBytes {
		return doc, nil, fmt.Errorf("larger than %d bytes", MaxSEOReportBytes)
	}
	var given, kept any
	if err := json.Unmarshal(raw, &given); err != nil {
		return doc, nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return doc, nil, err
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return doc, nil, err
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		return doc, nil, err
	}
	if !reflect.DeepEqual(given, kept) {
		return doc, nil, errors.New("keys must be exactly those of the contract, and only metrics, geo, gsc, cluster and service may be null")
	}
	return doc, data, nil
}

func (doc seoDocument) validate() error {
	if !isDate(doc.MeasuredOn) {
		return errors.New("measured_on must be YYYY-MM-DD")
	}
	seen := map[[2]string]bool{}
	for _, row := range doc.Geo {
		key := [2]string{row.Engine, row.Kind}
		switch {
		case !slices.Contains([]string{"google", "aimode", "chatgpt", "gemini"}, row.Engine):
			return fmt.Errorf("unknown engine %q", row.Engine)
		case row.Kind != "info" && row.Kind != "hire":
			return fmt.Errorf("unknown kind %q", row.Kind)
		case row.Hit < 0 || row.Hit > row.Measured || row.Measured > row.Asked:
			return fmt.Errorf("%s/%s: need 0 <= hit <= measured <= asked", row.Engine, row.Kind)
		case seen[key]:
			return fmt.Errorf("%s/%s appears twice", row.Engine, row.Kind)
		}
		seen[key] = true
	}
	if doc.GSC == nil {
		return nil
	}
	if !isDate(doc.GSC.From) || !isDate(doc.GSC.To) || doc.GSC.From > doc.GSC.To {
		return errors.New("gsc.from and gsc.to must be YYYY-MM-DD with from <= to")
	}
	for _, totals := range []*gscTotals{doc.GSC.Cluster, doc.GSC.Service} {
		if totals != nil && (isNegative(totals.Clicks) || isNegative(totals.Impressions) || isNegative(totals.Position)) {
			return errors.New("gsc numbers must not be negative")
		}
	}
	return nil
}

func isDate(value string) bool {
	_, err := time.Parse(time.DateOnly, value)
	return err == nil
}

func isNegative[T int | float64](value *T) bool {
	return value != nil && *value < 0
}

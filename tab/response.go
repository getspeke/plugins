package tab

import (
	"errors"
	"fmt"
	"math"
)

// Response is the entire provider payload. Rows are positional, with
// string or float64 cells in the order declared by the block's columns.
type Response struct {
	Version int                `json:"version"`
	Period  string             `json:"period"`
	Metrics map[string]float64 `json:"metrics"`
	Tables  map[string][][]any `json:"tables"`
}

// DecodeResponse validates the provider's bytes for a specific selection.
// Limit the body to MaxResponseBytes+1 before reading it into memory.
func (m Manifest) DecodeResponse(data []byte, period string) (Response, error) {
	if err := m.Validate(); err != nil {
		return Response{}, err
	}
	if !m.ValidPeriod(period) {
		return Response{}, errors.New("undeclared period")
	}
	var r Response
	if err := decode(data, MaxResponseBytes, &r); err != nil {
		return Response{}, err
	}
	if r.Version != Version || r.Period != period || r.Metrics == nil || r.Tables == nil {
		return Response{}, errors.New("expected response version 1, requested period, metrics and tables")
	}
	metrics, tables := 0, 0
	for _, b := range m.Blocks {
		switch b.Type {
		case KPI:
			n, ok := r.Metrics[b.Key]
			if !ok || !b.Format.validNumber(n) {
				return Response{}, fmt.Errorf("metrics.%s: missing or invalid number", b.Key)
			}
			metrics++
		case Table, BarChart:
			rows, ok := r.Tables[b.Key]
			if !ok || len(rows) > 100 {
				return Response{}, fmt.Errorf("tables.%s: expected 0–100 rows", b.Key)
			}
			for i, row := range rows {
				if len(row) != len(b.Columns) {
					return Response{}, fmt.Errorf("tables.%s[%d]: wrong column count", b.Key, i)
				}
				for j, cell := range row {
					if !b.Columns[j].Format.validCell(cell) {
						return Response{}, fmt.Errorf("tables.%s[%d][%d]: expected %s", b.Key, i, j, b.Columns[j].Format)
					}
				}
			}
			tables++
		}
	}
	if metrics != len(r.Metrics) || tables != len(r.Tables) {
		return Response{}, errors.New("unexpected metric or table")
	}
	return r, nil
}

func (f Format) validNumber(n float64) bool {
	return math.Abs(n) <= 1e12 && (f != Integer || math.Trunc(n) == n)
}

func (f Format) validCell(cell any) bool {
	if f == PlainText {
		s, ok := cell.(string)
		return ok && plain(s, 256)
	}
	n, ok := cell.(float64)
	return ok && f.validNumber(n)
}

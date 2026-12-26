package main

import (
	"encoding/csv"
	"strings"
)

// parseCSV reads a table as a 2-D array of str. Rows must be equally long.
func parseCSV(text string) (Value, error) {
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff"))).ReadAll()
	if err != nil {
		return nil, errf("csv: %v", err)
	}
	if len(rows) == 0 {
		return vector([]Value{}), nil
	}
	out := &Array{Shape: []int{len(rows), len(rows[0])}}
	for _, row := range rows {
		for _, cell := range row {
			out.Data = append(out.Data, cell)
		}
	}
	return out, nil
}

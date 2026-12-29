package csvimport

import (
	"slices"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

// ExportHeader is the header of the app's own export, by which an import recognises it.
var ExportHeader = []string{"date", "type", "amount", "source", "to_source", "category", "income_kind", "adds_to_budget", "note"}

const errOtherSource = "this row belongs to another source"

func isExportHeader(fields []string) bool {
	return len(fields) == len(ExportHeader) && slices.Equal(headerCells(fields), ExportHeader)
}

// exportRow holds what an export says about the sources of the row with the same index.
type exportRow struct {
	transfer bool
	from, to string
}

func newExportRow(fields []string) exportRow {
	if len(fields) < 5 {
		return exportRow{}
	}
	return exportRow{
		transfer: fields[1] == string(txn.Transfer),
		// description undoes the formula escape.
		from: description(fields[3]), to: description(fields[4]),
	}
}

func (r exportRow) involves(source string) bool {
	return source != "" && (r.from == source || r.to == source)
}

// sign returns the sign of a transfer seen from source, or 0 when the row doesn't decide it.
func (r exportRow) sign(source string) int64 {
	switch {
	case !r.transfer || r.from == r.to:
		return 0
	case r.to == source:
		return 1
	}
	return -1
}

// TakeSide gives the rows of an exported file the signs of one source and refuses the rows of others. That is
// the source the file is imported into when the file names it, else the one the file is about. Other files stay as they are.
func (t *Table) TakeSide(source string) {
	if t.export == nil {
		return
	}
	side := description(source)
	if !slices.ContainsFunc(t.export, func(r exportRow) bool { return r.involves(side) }) {
		side = t.exportedSource()
	}
	for i, e := range t.export {
		r := &t.Rows[i]
		if r.Err != "" {
			continue
		}
		if !e.involves(side) {
			*r = Row{Line: r.Line, Err: errOtherSource}
			continue
		}
		if sign := e.sign(side); sign != 0 {
			r.Cents = sign * max(r.Cents, -r.Cents)
		}
	}
}

// exportedSource returns the source that every usable row involves, or "". Files with only transfers between
// two sources are about the one whose signs they already have, else about the first row's sender.
func (t *Table) exportedSource() string {
	var common []string
	first := true
	for i, e := range t.export {
		if t.Rows[i].Err != "" {
			continue
		}
		if first {
			common, first = slices.Compact([]string{e.from, e.to}), false
		}
		common = slices.DeleteFunc(common, func(s string) bool { return !e.involves(s) })
	}
	if len(common) == 0 {
		return ""
	}
	fitting := slices.DeleteFunc(slices.Clone(common), func(s string) bool {
		for i, e := range t.export {
			if t.Rows[i].Err == "" && e.sign(s)*t.Rows[i].Cents < 0 {
				return true
			}
		}
		return false
	})
	if len(fitting) == 1 {
		return fitting[0]
	}
	return common[0]
}

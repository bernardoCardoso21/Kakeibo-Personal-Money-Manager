package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func (a *API) PreviewImport(ctx context.Context, req gen.PreviewImportRequestObject) (gen.PreviewImportResponseObject, error) {
	b := req.Body
	var mapping *csvimport.Mapping
	if b.Mapping != nil {
		m := fromCsvMapping(*b.Mapping)
		mapping = &m
	}
	p, err := a.Imports.Preview(ctx, userID(ctx), b.SourceId, b.Content, mapping)
	if err != nil {
		return nil, err
	}
	rows := make([]gen.ImportPreviewRow, len(p.Rows))
	for i, r := range p.Rows {
		rows[i] = toImportPreviewRow(r)
	}
	return gen.PreviewImport200JSONResponse{
		Columns: p.Columns, Sample: p.Sample, Mapping: toCsvMapping(p.Mapping), Rows: rows,
	}, nil
}

func (a *API) CreateImport(ctx context.Context, req gen.CreateImportRequestObject) (gen.CreateImportResponseObject, error) {
	b := req.Body
	rows := make([]service.ImportRow, len(b.Rows))
	for i, r := range b.Rows {
		rows[i] = service.ImportRow{
			Key: r.Key, Type: txn.Type(r.Type), Date: r.Date.Time, Amount: *fromMoney(&r.Amount), Note: r.Note,
			CategoryID: r.CategoryId, IncomeKind: incomeKind(r.IncomeKind), AddsToBudget: r.AddsToBudget,
			OtherSourceID: r.OtherSourceId,
		}
	}
	res, err := a.Imports.Create(ctx, userID(ctx), service.ImportInput{
		SourceID: b.SourceId, FileName: b.FileName, Mapping: fromCsvMapping(b.Mapping), Rows: rows,
	})
	if err != nil {
		return nil, err
	}
	out := gen.ImportResult{ImportId: res.ID, Imported: res.Imported, Skipped: res.Skipped}
	if res.ID == nil {
		return gen.CreateImport200JSONResponse(out), nil
	}
	return gen.CreateImport201JSONResponse(out), nil
}

func (a *API) ListImports(ctx context.Context, _ gen.ListImportsRequestObject) (gen.ListImportsResponseObject, error) {
	rows, err := a.Imports.List(ctx, userID(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]gen.Import, len(rows))
	for i, r := range rows {
		items[i] = gen.Import{
			Id: r.Import.ID, SourceId: r.Import.SourceID, FileName: r.Import.FileName,
			TransactionCount: int(r.TransactionCount), CreatedAt: r.Import.CreatedAt.Time,
		}
	}
	return gen.ListImports200JSONResponse{Items: items}, nil
}

func (a *API) UndoImport(ctx context.Context, req gen.UndoImportRequestObject) (gen.UndoImportResponseObject, error) {
	if err := a.Imports.Undo(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.UndoImport204Response{}, nil
}

func fromCsvMapping(m gen.CsvMapping) csvimport.Mapping {
	var headerCells []string
	if m.HeaderCells != nil {
		headerCells = *m.HeaderCells
	}
	return csvimport.Mapping{
		Delimiter: m.Delimiter, HeaderLine: m.HeaderLine, HeaderCells: headerCells, Date: m.DateColumn,
		DateFormat: csvimport.DateFormat(m.DateFormat), Description: m.DescriptionColumn,
		DecimalSep: string(m.DecimalSeparator), Amount: m.AmountColumn, Debit: m.DebitColumn, Credit: m.CreditColumn,
	}
}

func toCsvMapping(m csvimport.Mapping) gen.CsvMapping {
	var headerCells *[]string
	if m.HeaderCells != nil {
		headerCells = &m.HeaderCells
	}
	return gen.CsvMapping{
		Delimiter: m.Delimiter, HeaderLine: m.HeaderLine, HeaderCells: headerCells, DateColumn: m.Date,
		DateFormat: gen.CsvMappingDateFormat(m.DateFormat), DescriptionColumn: m.Description,
		DecimalSeparator: gen.CsvMappingDecimalSeparator(m.DecimalSep),
		AmountColumn:     m.Amount, DebitColumn: m.Debit, CreditColumn: m.Credit,
	}
}

func toImportPreviewRow(r service.ImportPreviewRow) gen.ImportPreviewRow {
	out := gen.ImportPreviewRow{Line: r.Line, Status: gen.ImportRowStatus(r.Status)}
	if r.Status == service.ImportError {
		out.Error = &r.Err
		return out
	}
	amount := eurMoney(r.Cents)
	out.Key, out.Date, out.Amount = &r.Key, &openapi_types.Date{Time: r.Date}, &amount
	out.Description, out.CategoryId = &r.Description, &r.Suggestion.CategoryID
	if k := r.Suggestion.IncomeKind; k != nil {
		kind := gen.IncomeKind(*k)
		out.IncomeKind, out.AddsToBudget = &kind, new(bool)
	}
	if d := r.DuplicateOf; d != nil {
		out.DuplicateOf = &gen.ImportDuplicate{Id: d.ID, Date: openapi_types.Date{Time: d.Date}, Note: d.Note}
	}
	return out
}

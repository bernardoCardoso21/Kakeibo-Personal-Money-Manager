package http

import (
	"context"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

func (a *API) PreviewImport(context.Context, gen.PreviewImportRequestObject) (gen.PreviewImportResponseObject, error) {
	return nil, errNotImplemented
}

func (a *API) CreateImport(context.Context, gen.CreateImportRequestObject) (gen.CreateImportResponseObject, error) {
	return nil, errNotImplemented
}

func (a *API) ListImports(context.Context, gen.ListImportsRequestObject) (gen.ListImportsResponseObject, error) {
	return nil, errNotImplemented
}

func (a *API) UndoImport(context.Context, gen.UndoImportRequestObject) (gen.UndoImportResponseObject, error) {
	return nil, errNotImplemented
}

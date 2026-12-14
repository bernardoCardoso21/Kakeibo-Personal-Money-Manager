package http

import (
	"context"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

func (a *API) ListCategories(ctx context.Context, req gen.ListCategoriesRequestObject) (gen.ListCategoriesResponseObject, error) {
	var kind *string
	if req.Params.Kind != nil {
		k := string(*req.Params.Kind)
		kind = &k
	}
	include := req.Params.IncludeArchived != nil && *req.Params.IncludeArchived
	rows, err := a.Categories.List(ctx, userID(ctx), kind, include)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Category, len(rows))
	for i, c := range rows {
		items[i] = toCategory(c)
	}
	return gen.ListCategories200JSONResponse{Items: items}, nil
}

func (a *API) CreateCategory(ctx context.Context, req gen.CreateCategoryRequestObject) (gen.CreateCategoryResponseObject, error) {
	b := req.Body
	kind := string(b.Kind)
	c, err := a.Categories.Create(ctx, userID(ctx), service.CategoryFields{
		Name: &b.Name, Kind: &kind, Color: b.Color, Icon: b.Icon, SortOrder: b.SortOrder,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateCategory201JSONResponse(toCategory(c)), nil
}

func (a *API) UpdateCategory(ctx context.Context, req gen.UpdateCategoryRequestObject) (gen.UpdateCategoryResponseObject, error) {
	b := req.Body
	c, err := a.Categories.Update(ctx, userID(ctx), req.Id, service.CategoryFields{
		Name: b.Name, Color: b.Color, Icon: b.Icon, SortOrder: b.SortOrder,
	})
	if err != nil {
		return nil, err
	}
	return gen.UpdateCategory200JSONResponse(toCategory(c)), nil
}

func (a *API) ArchiveCategory(ctx context.Context, req gen.ArchiveCategoryRequestObject) (gen.ArchiveCategoryResponseObject, error) {
	c, err := a.Categories.Archive(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.ArchiveCategory200JSONResponse(toCategory(c)), nil
}

func toCategory(c db.Category) gen.Category {
	return gen.Category{
		Id: c.ID, Name: c.Name, Kind: gen.CategoryKind(c.Kind), Color: c.Color, Icon: c.Icon,
		IsSystem: c.IsSystem, SortOrder: int(c.SortOrder), ArchivedAt: timePtr(c.ArchivedAt),
	}
}

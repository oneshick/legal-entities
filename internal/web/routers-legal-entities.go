package web

import (
	"context"

	"github.com/krisch/crm-backend/domain"
	oapi "github.com/krisch/crm-backend/internal/web/ofederation"
	echo "github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func InitOpenAPILegalEntitiesRouters(a *Web, e *echo.Echo) {
	logrus.WithField("route", "legalEntities").Debug("routes initialization")

	midlewares := []oapi.StrictMiddlewareFunc{
		ValidateStructMiddeware,
		AuthMiddeware(a.app, []string{}),
	}

	handlers := oapi.NewStrictHandler(a, midlewares)
	oapi.RegisterHandlers(e, handlers)
}

func (a *Web) PostLegalEntities(_ context.Context, request oapi.PostLegalEntitiesRequestObject) (oapi.PostLegalEntitiesResponseObject, error) {
	entity := domain.NewLegalEntity(request.Body.Name)

	createdEntity, err := a.app.LegalEntitiesService.Create(entity)
	if err != nil {
		return nil, err
	}

	dto := oapi.LegalEntityDTO{
		Uuid:      createdEntity.UUID,
		Name:      createdEntity.Name,
		CreatedAt: createdEntity.CreatedAt,
		UpdatedAt: createdEntity.UpdatedAt,
		DeletedAt: createdEntity.DeletedAt,
	}

	return oapi.PostLegalEntities201JSONResponse(dto), nil
}

func (a *Web) GetLegalEntities(_ context.Context, _ oapi.GetLegalEntitiesRequestObject) (oapi.GetLegalEntitiesResponseObject, error) {
	entities, err := a.app.LegalEntitiesService.GetAll()
	if err != nil {
		return nil, err
	}

	dtos := make([]oapi.LegalEntityDTO, len(entities))
	for i, e := range entities {
		dtos[i] = oapi.LegalEntityDTO{
			Uuid:      e.UUID,
			Name:      e.Name,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: e.DeletedAt,
		}
	}

	return oapi.GetLegalEntities200JSONResponse(dtos), nil
}

func (a *Web) PatchLegalEntitiesID(_ context.Context, request oapi.PatchLegalEntitiesIDRequestObject) (oapi.PatchLegalEntitiesIDResponseObject, error) {
	updatedEntity, err := a.app.LegalEntitiesService.Update(request.ID, request.Body.Name)
	if err != nil {
		return nil, err
	}

	dto := oapi.LegalEntityDTO{
		Uuid:      updatedEntity.UUID,
		Name:      updatedEntity.Name,
		CreatedAt: updatedEntity.CreatedAt,
		UpdatedAt: updatedEntity.UpdatedAt,
		DeletedAt: updatedEntity.DeletedAt,
	}

	return oapi.PatchLegalEntitiesID200JSONResponse(dto), nil
}

func (a *Web) DeleteLegalEntitiesID(_ context.Context, request oapi.DeleteLegalEntitiesIDRequestObject) (oapi.DeleteLegalEntitiesIDResponseObject, error) {
	if err := a.app.LegalEntitiesService.Delete(request.ID); err != nil {
		return nil, err
	}

	return oapi.DeleteLegalEntitiesID204Response{}, nil
}

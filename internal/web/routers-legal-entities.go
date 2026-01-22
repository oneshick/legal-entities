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

// ---------------- LEGAL ENTITIES ----------------

func (a *Web) PostLegalEntities(ctx context.Context, request oapi.PostLegalEntitiesRequestObject) (oapi.PostLegalEntitiesResponseObject, error) {
	entity := domain.NewLegalEntity(request.Body.Name)

	createdEntity, err := a.app.LegalEntitiesService.Create(ctx, entity)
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

func (a *Web) GetLegalEntities(ctx context.Context, _ oapi.GetLegalEntitiesRequestObject) (oapi.GetLegalEntitiesResponseObject, error) {
	entities, err := a.app.LegalEntitiesService.GetAll(ctx)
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

func (a *Web) PatchLegalEntitiesID(ctx context.Context, request oapi.PatchLegalEntitiesIDRequestObject) (oapi.PatchLegalEntitiesIDResponseObject, error) {
	updatedEntity, err := a.app.LegalEntitiesService.Update(ctx, request.ID, request.Body.Name)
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

func (a *Web) DeleteLegalEntitiesID(ctx context.Context, request oapi.DeleteLegalEntitiesIDRequestObject) (oapi.DeleteLegalEntitiesIDResponseObject, error) {
	if err := a.app.LegalEntitiesService.Delete(ctx, request.ID); err != nil {
		return nil, err
	}

	return oapi.DeleteLegalEntitiesID204Response{}, nil
}

// ---------------- BANK ACCOUNTS ----------------.
func (a *Web) GetBankAccount(ctx context.Context, _ oapi.GetBankAccountRequestObject) (oapi.GetBankAccountResponseObject, error) {
	accs, err := a.app.BankAccountsService.GetAllBankAccounts(ctx)
	if err != nil {
		return nil, err
	}

	dtos := make([]oapi.BankAccountDTO, len(accs))
	for i := range accs {
		acc := &accs[i]
		dtos[i] = oapi.BankAccountDTO{
			Uuid:                 &acc.UUID,
			LegalEntityId:        &acc.LegalEntityID,
			Bic:                  &acc.Bic,
			BankName:             &acc.BankName,
			Address:              &acc.Address,
			CorrespondentAccount: &acc.CorrespondentAccount,
			CurrentAccount:       &acc.CurrentAccount,
			Currency:             &acc.Currency,
			Comment:              &acc.Comment,
			CreatedAt:            &acc.CreatedAt,
			UpdatedAt:            &acc.UpdatedAt,
			DeletedAt:            acc.DeletedAt,
		}
	}

	return oapi.GetBankAccount200JSONResponse(dtos), nil
}

func (a *Web) PostBankAccount(ctx context.Context, req oapi.PostBankAccountRequestObject) (oapi.PostBankAccountResponseObject, error) {
	acc, err := domain.NewBankAccount(
		*req.Body.Bic,
		*req.Body.BankName,
		*req.Body.Address,
		*req.Body.Currency,
		*req.Body.CurrentAccount,
		*req.Body.CorrespondentAccount,
		*req.Body.LegalEntityId,
	)
	if err != nil {
		return nil, err
	}

	if req.Body.Comment != nil {
		acc.Comment = *req.Body.Comment
	}

	createdAcc, err := a.app.BankAccountsService.CreateBankAccount(ctx, acc)
	if err != nil {
		return nil, err
	}

	dto := oapi.BankAccountDTO{
		Uuid:                 &createdAcc.UUID,
		LegalEntityId:        &createdAcc.LegalEntityID,
		Bic:                  &createdAcc.Bic,
		BankName:             &createdAcc.BankName,
		Address:              &createdAcc.Address,
		CorrespondentAccount: &createdAcc.CorrespondentAccount,
		CurrentAccount:       &createdAcc.CurrentAccount,
		Currency:             &createdAcc.Currency,
		Comment:              &createdAcc.Comment,
		CreatedAt:            &createdAcc.CreatedAt,
		UpdatedAt:            &createdAcc.UpdatedAt,
		DeletedAt:            createdAcc.DeletedAt,
	}

	return oapi.PostBankAccount201JSONResponse(dto), nil
}

func (a *Web) PatchBankAccountsAccountID(ctx context.Context, req oapi.PatchBankAccountsAccountIDRequestObject) (oapi.PatchBankAccountsAccountIDResponseObject, error) {
	acc := &domain.BankAccount{
		UUID:                 req.AccountID,
		Bic:                  *req.Body.Bic,
		BankName:             *req.Body.BankName,
		Address:              *req.Body.Address,
		CorrespondentAccount: *req.Body.CorrespondentAccount,
		CurrentAccount:       *req.Body.CurrentAccount,
		Currency:             *req.Body.Currency,
		Comment:              *req.Body.Comment,
	}

	updatedAcc, err := a.app.BankAccountsService.UpdateBankAccount(ctx, acc)
	if err != nil {
		return nil, err
	}

	dto := oapi.BankAccountDTO{
		Uuid:                 &updatedAcc.UUID,
		LegalEntityId:        &updatedAcc.LegalEntityID,
		Bic:                  &updatedAcc.Bic,
		BankName:             &updatedAcc.BankName,
		Address:              &updatedAcc.Address,
		CorrespondentAccount: &updatedAcc.CorrespondentAccount,
		CurrentAccount:       &updatedAcc.CurrentAccount,
		Currency:             &updatedAcc.Currency,
		Comment:              &updatedAcc.Comment,
		CreatedAt:            &updatedAcc.CreatedAt,
		UpdatedAt:            &updatedAcc.UpdatedAt,
		DeletedAt:            updatedAcc.DeletedAt,
	}

	return oapi.PatchBankAccountsAccountID200JSONResponse(dto), nil
}

func (a *Web) DeleteBankAccountsAccountID(ctx context.Context, req oapi.DeleteBankAccountsAccountIDRequestObject) (oapi.DeleteBankAccountsAccountIDResponseObject, error) {
	if err := a.app.BankAccountsService.DeleteBankAccount(ctx, req.AccountID); err != nil {
		return nil, err
	}

	return oapi.DeleteBankAccountsAccountID204Response{}, nil
}

func (a *Web) GetLegalEntitiesIDBankAccounts(ctx context.Context, req oapi.GetLegalEntitiesIDBankAccountsRequestObject) (oapi.GetLegalEntitiesIDBankAccountsResponseObject, error) {
	accs, err := a.app.BankAccountsService.GetBankAccountsByLegalEntityID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	dtos := make([]oapi.BankAccountDTO, len(accs))
	for i := range accs {
		acc := &accs[i]
		dtos[i] = oapi.BankAccountDTO{
			Uuid:                 &acc.UUID,
			LegalEntityId:        &acc.LegalEntityID,
			Bic:                  &acc.Bic,
			BankName:             &acc.BankName,
			Address:              &acc.Address,
			CorrespondentAccount: &acc.CorrespondentAccount,
			CurrentAccount:       &acc.CurrentAccount,
			Currency:             &acc.Currency,
			Comment:              &acc.Comment,
			CreatedAt:            &acc.CreatedAt,
			UpdatedAt:            &acc.UpdatedAt,
			DeletedAt:            acc.DeletedAt,
		}
	}

	return oapi.GetLegalEntitiesIDBankAccounts200JSONResponse(dtos), nil
}

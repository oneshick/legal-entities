package web

import (
	"context"
	"time"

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

// ---------------- BANK ACCOUNTS ----------------

func (a *Web) PostLegalEntitiesIDBankAccount(_ context.Context, request oapi.PostLegalEntitiesIDBankAccountRequestObject) (oapi.PostLegalEntitiesIDBankAccountResponseObject, error) {
	acc, err := domain.NewBankAccount(
		*request.Body.Bic,
		*request.Body.BankName,
		*request.Body.Address,
		*request.Body.Currency,
		*request.Body.CurrentAccount,
		*request.Body.CorrespondentAccount,
		request.ID,
	)
	if err != nil {
		return nil, err
	}

	acc.Comment = ""
	if request.Body.Comment != nil {
		acc.Comment = *request.Body.Comment
	}

	createdAcc, err := a.app.BankAccountsService.CreateBankAccount(acc)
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

	return oapi.PostLegalEntitiesIDBankAccount201JSONResponse(dto), nil
}

func (a *Web) GetLegalEntitiesIDBankAccount(_ context.Context, request oapi.GetLegalEntitiesIDBankAccountRequestObject) (oapi.GetLegalEntitiesIDBankAccountResponseObject, error) {
	accs, err := a.app.BankAccountsService.GetAllBankAccounts(request.ID)
	if err != nil {
		return nil, err
	}

	if len(accs) == 0 {
		msg := "No bank accounts found for this legal entity"
		return oapi.GetLegalEntitiesIDBankAccount404JSONResponse(
			oapi.ErrorResponse{
				Message: &msg,
			},
		), nil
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

	return oapi.GetLegalEntitiesIDBankAccount200JSONResponse(dtos), nil
}

func (a *Web) PatchLegalEntitiesIDBankAccountsAccountID(_ context.Context, request oapi.PatchLegalEntitiesIDBankAccountsAccountIDRequestObject) (oapi.PatchLegalEntitiesIDBankAccountsAccountIDResponseObject, error) {
	acc, err := a.app.BankAccountsService.GetBankAccountByID(request.AccountID)
	if err != nil {
		return nil, err
	}

	if v := request.Body.Bic; v != nil {
		acc.Bic = *v
	}
	if v := request.Body.BankName; v != nil {
		acc.BankName = *v
	}
	if v := request.Body.Address; v != nil {
		acc.Address = *v
	}
	if v := request.Body.CorrespondentAccount; v != nil {
		acc.CorrespondentAccount = *v
	}
	if v := request.Body.CurrentAccount; v != nil {
		acc.CurrentAccount = *v
	}
	if v := request.Body.Currency; v != nil {
		acc.Currency = *v
	}
	if v := request.Body.Comment; v != nil {
		acc.Comment = *v
	}

	acc.UpdatedAt = time.Now()

	updatedAcc, err := a.app.BankAccountsService.UpdateBankAccount(acc)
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

	return oapi.PatchLegalEntitiesIDBankAccountsAccountID200JSONResponse(dto), nil
}

func (a *Web) DeleteLegalEntitiesIDBankAccountsAccountID(_ context.Context, req oapi.DeleteLegalEntitiesIDBankAccountsAccountIDRequestObject) (oapi.DeleteLegalEntitiesIDBankAccountsAccountIDResponseObject, error) {
	if err := a.app.BankAccountsService.DeleteBankAccount(req.AccountID); err != nil {
		return nil, err
	}

	return oapi.DeleteLegalEntitiesIDBankAccountsAccountID204Response{}, nil
}

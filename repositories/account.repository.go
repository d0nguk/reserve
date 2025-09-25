package repositories

import (
	"fmt"
	"reserve_backend/common/constants"
	"reserve_backend/common/structs/schemas"
	"reserve_backend/common/utils"
)

// type AccountRepository interface {
// 	FindAccounts() ([]schemas.AccountSchema, error)
// 	FindAccount(id string) (schemas.AccountSchema, error)
// 	InsertAccount(id string, password string, name string, permission string) error
// 	UpdateAccount(account schemas.AccountSchema) error
// 	DeleteAccount(id string) error
// 	UpdateWarningCountToZeroInAllAccounts() error
// }

type AccountRepository struct{}

var accountRepositoryInstance *AccountRepository = nil

func AccountRepositoryInstance() *AccountRepository {
	if accountRepositoryInstance == nil {
		accountRepositoryInstance = &AccountRepository{}
	}
	return accountRepositoryInstance
}

func (r *AccountRepository) FindAccount(id string) (schemas.AccountSchema, error) {
	filter := map[string]interface{}{
		"id": id,
	}

	account, findErr := utils.FindOne[schemas.AccountSchema](constants.COLLECTION_ACCOUNT, filter)

	if findErr != nil {
		return schemas.AccountSchema{}, findErr
	}

	// accountStruct, parseErr := utils.ConvertInterfaceToStruct[schemas.AccountSchema](account)
	// if parseErr != nil {
	// 	return nil, parseErr
	// }

	return account, nil
}

func (r *AccountRepository) FindAccounts() ([]schemas.AccountSchema, error) {
	accounts, findErr := utils.Find[schemas.AccountSchema](constants.COLLECTION_ACCOUNT, map[string]interface{}{})

	if findErr != nil {
		return nil, findErr
	}

	// accountSlice, parseErr := utils.ConvertInterfaceToStructSlice[schemas.AccountSchema](accounts)
	// if parseErr != nil {
	// 	return nil, parseErr
	// }

	return accounts, nil
}

func (r *AccountRepository) UpdateAccount(account schemas.AccountSchema) error {
	filter := map[string]interface{}{
		"id": account.Id,
	}

	update := map[string]interface{}{
		"$set": account,
	}

	return utils.UpdateOne(constants.COLLECTION_ACCOUNT, filter, update)
}

func (r *AccountRepository) InsertAccount(id string, password string, name string, permission string) error {
	count, err := utils.GetDocumentCount(constants.COLLECTION_ACCOUNT, map[string]interface{}{
		"id": id,
	})

	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("이미 존재하는 아이디입니다. (%s)", id)
	}

	var newAccount schemas.AccountSchema

	newAccount.Id = id
	newAccount.Name = name
	pass, err := utils.EncryptString(password)
	if err != nil {
		return err
	}
	newAccount.Password = pass
	// todo: 권한 추가 필요
	newAccount.Permission = permission

	newAccount.WarningCount = 0
	newAccount.DeniedDuration = ""
	// todo: 권한 따라 분기
	newAccount.RemainedReservation = 0
	newAccount.TotalReservation = 0

	err = utils.InsertOne(constants.COLLECTION_ACCOUNT, newAccount)
	if err != nil {
		return err
	}

	return nil
}

func (r *AccountRepository) DeleteAccount(id string) error {
	deleteErr := utils.DeleteOne(constants.COLLECTION_ACCOUNT, map[string]interface{}{
		"id": id,
	})

	return deleteErr
}

func (r *AccountRepository) UpdateWarningCountToZeroInAllAccounts() error {
	filter := map[string]interface{}{}

	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"warningCount":   0,
			"deniedDuration": "",
		},
	}

	return utils.UpdateMany(constants.COLLECTION_ACCOUNT, filter, update)
}

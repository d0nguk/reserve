package account

import (
	"reserve_backend/common/structs/dto"
	"reserve_backend/repositories"
	"time"
)

// type AccountService interface {
// 	GetAccountList() ([]dto.GetAccountListResponse, error)
// 	GetAccountDetail(id string) (dto.GetAccountDetailResponse, error)
// 	CreateAccount(id string, password string, name string, permission string) error
// 	EditAccount(body dto.EditAccountRequest) error
// 	DeleteAccount(id string) error
// 	ResetWarningCount() error
// }

type AccountService struct {
	accountRepository *repositories.AccountRepository
	reserveRepository *repositories.ReserveRepository
}

var accountServiceInstance *AccountService = nil

func AccountServiceInstance() *AccountService {
	if accountServiceInstance == nil {
		accountServiceInstance = &AccountService{
			accountRepository: repositories.AccountRepositoryInstance(),
			reserveRepository: repositories.ReserveRepositoryInstance(),
		}
	}

	return accountServiceInstance
}

func (s *AccountService) GetAccountList() ([]dto.GetAccountListResponse, error) {
	accounts, err := s.accountRepository.FindAccounts()
	if err != nil {
		return nil, err
	}

	res := []dto.GetAccountListResponse{}
	for _, v := range accounts {
		res = append(res, dto.GetAccountListResponse{
			Id:         v.Id,
			Name:       v.Name,
			Permission: v.Permission,
		})
	}

	return res, nil
}

func (s *AccountService) GetAccountDetail(id string) (dto.GetAccountDetailResponse, error) {
	account, err := s.accountRepository.FindAccount(id)
	if err != nil {
		return dto.GetAccountDetailResponse{}, err
	}

	reserves, err := s.reserveRepository.FindReserveListByAccount(id)
	if err != nil {
		return dto.GetAccountDetailResponse{}, err
	}

	deniedDuration := account.DeniedDuration
	if deniedDuration != "" {
		deniedDuration = account.DeniedDuration[0:10]
	}

	res := dto.GetAccountDetailResponse{
		Id:                  account.Id,
		Name:                account.Name,
		Permission:          account.Permission,
		DeniedDuration:      deniedDuration,
		WarningCount:        int(account.WarningCount),
		RemainedReservation: int(account.RemainedReservation),
		TotalReservation:    int(account.TotalReservation),
		Reserves:            reserves,
	}

	return res, nil
}

func (s *AccountService) CreateAccount(id string, password string, name string, permission string) error {
	return s.accountRepository.InsertAccount(id, password, name, permission)
}

func (s *AccountService) EditAccount(body dto.EditAccountRequest) error {
	account, err := s.accountRepository.FindAccount(body.Id)
	if err != nil {
		return err
	}

	account.Name = body.Name
	account.Permission = body.Permission
	account.WarningCount = int64(body.WarningCount)
	account.RemainedReservation = int64(body.ReserveCount)

	current := time.Now()
	offset := time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, current.Location())

	switch {
	case account.WarningCount >= 4:
		account.DeniedDuration = offset.AddDate(0, 0, 27).Format(time.RFC3339)
	case account.WarningCount >= 3:
		account.DeniedDuration = offset.AddDate(0, 0, 13).Format(time.RFC3339)
	case account.WarningCount >= 2:
		account.DeniedDuration = offset.AddDate(0, 0, 6).Format(time.RFC3339)
	case account.WarningCount <= 1:
		account.DeniedDuration = ""
	}

	return s.accountRepository.UpdateAccount(account)
}

func (s *AccountService) DeleteAccount(id string) error {
	err := s.accountRepository.DeleteAccount(id)
	if err != nil {
		return err
	}

	err = s.reserveRepository.DeleteReserveInId(id)
	if err != nil {
		return err
	}

	return nil
}

func (s *AccountService) ResetWarningCount() error {
	return s.accountRepository.UpdateWarningCountToZeroInAllAccounts()
}

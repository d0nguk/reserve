package auth

import (
	"fmt"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/utils"
	"reserve_backend/repositories"
)

type AuthService interface {
	GenerateToken(id string) (dto.LoginResponse, error)
	Login(id string, password string) (dto.LoginResponse, error)
	LoginAdmin(id string, password string) (dto.LoginResponse, error)
}

type AuthServiceImpl struct {
	accountRepository *repositories.AccountRepository
}

var authServiceInstance AuthService = nil

func AuthServiceInstance() AuthService {
	if authServiceInstance == nil {
		authServiceInstance = &AuthServiceImpl{
			accountRepository: repositories.AccountRepositoryInstance(),
		}
	}

	return authServiceInstance
}

func (s *AuthServiceImpl) GenerateToken(id string) (dto.LoginResponse, error) {
	account, err := s.accountRepository.FindAccount(id)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	token := utils.GenerateToken(map[string]interface{}{
		"id":         account.Id,
		"name":       account.Name,
		"permission": account.Permission,
	})

	return dto.LoginResponse{
		Id:         account.Id,
		Name:       account.Name,
		Permission: account.Permission,
		Token:      token,
	}, nil
}

func (s *AuthServiceImpl) Login(id string, password string) (dto.LoginResponse, error) {
	account, err := s.accountRepository.FindAccount(id)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	if !utils.CompareString(account.Password, password) {
		return dto.LoginResponse{}, fmt.Errorf("입력 정보를 확인해주세요.")
	}

	token := utils.GenerateToken(map[string]interface{}{
		"id":         account.Id,
		"name":       account.Name,
		"permission": account.Permission,
	})

	return dto.LoginResponse{
		Id:         account.Id,
		Name:       account.Name,
		Permission: account.Permission,
		Token:      token,
	}, nil
}

func (s *AuthServiceImpl) LoginAdmin(id string, password string) (dto.LoginResponse, error) {
	account, err := s.accountRepository.FindAccount(id)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	if account.Permission != "admin" {
		return dto.LoginResponse{}, fmt.Errorf("입력 정보를 확인해주세요.")
	}

	if !utils.CompareString(account.Password, password) {
		return dto.LoginResponse{}, fmt.Errorf("입력 정보를 확인해주세요.")
	}

	return dto.LoginResponse{
		Id:         account.Id,
		Name:       account.Name,
		Permission: account.Permission,
		Token:      "testtoken",
	}, nil
}

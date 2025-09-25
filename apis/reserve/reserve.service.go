package reserve

import (
	"errors"
	"fmt"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/structs/schemas"
	"reserve_backend/repositories"
	"strconv"
	"time"
)

type ReserveService struct {
	accountRepository *repositories.AccountRepository
	reserveRepository *repositories.ReserveRepository
}

var reserveServiceInstance *ReserveService = nil

func ReserveServiceInstance() *ReserveService {
	if reserveServiceInstance == nil {
		reserveServiceInstance = &ReserveService{
			accountRepository: repositories.AccountRepositoryInstance(),
			reserveRepository: repositories.ReserveRepositoryInstance(),
		}
	}

	return reserveServiceInstance
}

func (s *ReserveService) GetReserveList() ([]schemas.ReserveSchema, error) {
	return s.reserveRepository.FindReserveList()
}

func (s *ReserveService) GetReserveListByAccount(id string) ([]schemas.ReserveSchema, error) {
	return s.reserveRepository.FindReserveListByAccount(id)
}

func (s *ReserveService) GetReserveListByRoom(id string) ([]schemas.ReserveSchema, error) {
	return s.reserveRepository.FindReserveListByRoom(id)
}

func (s *ReserveService) GetReserveListByRoomAndDate(id string, date string) ([]dto.GetReservationListByRoomAndDateResponse, error) {
	parsed, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return nil, err
	}

	timeOclock := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, parsed.Location()).Format(time.RFC3339)

	return s.reserveRepository.FindReserveListByRoomAndDate(id, timeOclock)
}

func (s *ReserveService) checkDeniedDuration(account schemas.AccountSchema, reserveDateString string) error {
	if account.DeniedDuration == "" {
		return nil
	}

	deniedDuration, err := time.Parse(time.RFC3339, account.DeniedDuration)
	if err != nil {
		return err
	}
	reserveDate, err := time.Parse(time.RFC3339, reserveDateString)
	if err != nil {
		return err
	}

	if deniedDuration.After(reserveDate) {
		return fmt.Errorf("경고로 인해 %d년 %02d월 %02d일까지 예약할 수 없습니다", deniedDuration.Year(), deniedDuration.Month(), deniedDuration.Day())
	}

	return nil
}

func (s *ReserveService) checkReserveCount(account schemas.AccountSchema, body dto.ReserveRequest, timeOclock string, reserveCount int64) error {
	var remainCount int64 = 99999
	var remainDailyCount int64 = 99999

	if account.Permission == "monthly" {
		remainCount = account.RemainedReservation
		userReserveCount, err := s.reserveRepository.FindReserveCountByAccountAndDate(body.UserId, timeOclock)
		if err != nil {
			return err
		}
		remainDailyCount = 2 - userReserveCount
	} else if account.Permission == "student" {
		userReserveCount, err := s.reserveRepository.FindReserveCountByAccountAndDate(body.UserId, timeOclock)
		if err != nil {
			return err
		}
		remainDailyCount = 2 - userReserveCount
	}

	if remainCount-reserveCount < 0 {
		return fmt.Errorf("남은 예약 횟수를 확인해주세요. (현재 %d회 남음)", remainCount)
	} else if remainDailyCount-reserveCount < 0 {
		return fmt.Errorf("남은 일일 예약 횟수를 확인해주세요. (현재 %d회 남음)", remainDailyCount)
	}

	return nil
}

func (s *ReserveService) updateUserReserveInfo(account schemas.AccountSchema, reserveCount int64) error {
	if account.Permission == "monthly" {
		account.RemainedReservation -= reserveCount
	}
	account.TotalReservation += reserveCount
	return s.accountRepository.UpdateAccount(account)
}

func (s *ReserveService) Reserve(body dto.ReserveRequest) error {
	parsed, err := time.Parse(time.RFC3339, body.ReserveDate)
	if err != nil {
		return err
	}
	timeOclock := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, parsed.Location()).Format(time.RFC3339)
	reserveCount := int64(len(body.ReserveTime))

	account, err := s.accountRepository.FindAccount(body.UserId)
	if err != nil {
		return err
	}

	err = s.checkDeniedDuration(account, body.ReserveDate)
	if err != nil {
		return err
	}

	err = s.checkReserveCount(account, body, timeOclock, reserveCount)
	if err != nil {
		return err
	}

	already, err := s.reserveRepository.CheckAlreadyExist(body.RoomId, timeOclock, body.ReserveTime)
	if err != nil {
		return err
	}

	if already {
		return errors.New("이미 예약된 시각입니다")
	}

	err = s.reserveRepository.InsertReserve(body.UserId, body.RoomId, timeOclock, body.ReserveTime)
	if err != nil {
		return err
	}

	return s.updateUserReserveInfo(account, reserveCount)
}

func (s *ReserveService) CancelReserve(body dto.CancelReserveRequest, userId string) error {
	caller, err := s.accountRepository.FindAccount(userId)
	if err != nil {
		return err
	}
	reserver, err := s.accountRepository.FindAccount(body.UserId)
	if err != nil {
		return err
	}

	if caller.Permission == "student" || caller.Permission == "monthly" {
		if userId != body.UserId {
			return fmt.Errorf("취소할 수 없는 예약입니다")
		}
	} else if caller.Permission == "teacher" {
		if reserver.Permission == "admin" {
			return fmt.Errorf("취소할 수 없는 예약입니다")
		}
	}

	parsed, err := time.Parse(time.RFC3339, body.ReserveDate)
	if err != nil {
		return err
	}
	timeOclock := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, parsed.Location()).Format(time.RFC3339)
	body.ReserveDate = timeOclock

	reserve, err := s.reserveRepository.FindReserveByAccountAndDate(body.RoomId, body.UserId, body.ReserveDate, body.ReserveTime)
	if err != nil {
		return err
	}

	lhsDate, _ := time.Parse(time.RFC3339, reserve.ReserveDate)
	timeToInt, _ := strconv.Atoi(body.ReserveTime)
	lhsDate = lhsDate.Add(time.Hour * time.Duration(timeToInt))
	rhsDate := time.Now()

	sub := lhsDate.Sub(rhsDate)

	if sub.Hours() < 0 {
		return fmt.Errorf("취소할 수 없는 예약입니다")
	} else if sub.Hours() < 0.5 {
		if caller.Permission == "student" || caller.Permission == "monthly" {
			return fmt.Errorf("예약 취소는 30분 전까지 가능합니다")
		}
	}

	err = s.reserveRepository.DeleteReserve(body.UserId, body.RoomId, body.ReserveDate, body.ReserveTime)
	if err != nil {
		return err
	}

	if reserver.Permission == "monthly" {
		reserver.RemainedReservation += 1
	}
	reserver.TotalReservation -= 1

	return s.accountRepository.UpdateAccount(reserver)
}

func (s *ReserveService) GetCancelableReserveList() ([]schemas.ReserveSchema, error) {
	return s.reserveRepository.FindCancelableReserveList()
}

package dto

import "reserve_backend/common/structs/schemas"

type (
	GetAccountDetailRequest struct {
		Id string `json:"id"`
	}

	CreateAccountRequest struct {
		Id         string `json:"id"`
		Name       string `json:"name"`
		Permission string `json:"permission"`
		Password   string `json:"password"`
	}

	EditAccountRequest struct {
		Id           string `json:"id"`
		Name         string `json:"name"`
		Permission   string `json:"permission"`
		WarningCount int    `json:"warningCount"`
		ReserveCount int    `json:"reserveCount"`
	}

	DeleteAccountRequest struct {
		Id string `json:"id"`
	}
)

type (
	GetAccountListResponse struct {
		Id         string `json:"id"`
		Name       string `json:"name"`
		Permission string `json:"permission"`
	}

	GetAccountDetailResponse struct {
		Id                  string                  `json:"id"`
		Name                string                  `json:"name"`
		Permission          string                  `json:"permission"`
		DeniedDuration      string                  `json:"deniedDuration"`
		WarningCount        int                     `json:"warningCount"`
		RemainedReservation int                     `json:"remainedReservation"`
		TotalReservation    int                     `json:"totalReservation"`
		Reserves            []schemas.ReserveSchema `json:"reserves"`
	}
)
type AddWarningDTO struct {
	Id      string `json:"id"`
	Warning int64  `json:"warning"`
}

type ResetWarningDTO struct {
	Id string `json:"id"`
}

type AddReservationCountDTO struct {
	Id               string `json:"id"`
	ReservationCount int64  `json:"reservationCount"`
}

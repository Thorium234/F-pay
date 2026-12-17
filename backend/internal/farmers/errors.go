package farmers

import (
	"net/http"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

var (
	// ErrFarmerNotFound is returned when a farmer relationship does not exist in the company.
	ErrFarmerNotFound = httpx.NewError(http.StatusNotFound, "FARMER_NOT_FOUND", "Farmer not found.", nil)
	// ErrFarmerNumberExists is returned when the farmer number is already used in the company.
	ErrFarmerNumberExists = httpx.NewError(http.StatusConflict, "FARMER_NUMBER_EXISTS", "A farmer with this farmer number already exists in this company.", nil)
	// ErrFarmerPhoneExists is returned when the primary phone already belongs to a farmer in the company.
	ErrFarmerPhoneExists = httpx.NewError(http.StatusConflict, "FARMER_PHONE_EXISTS", "A farmer with this phone number already exists in this company. Check for duplicates first.", nil)
	// ErrFarmerInactive is returned when deactivating a farmer that is already inactive.
	ErrFarmerInactive = httpx.NewError(http.StatusConflict, "FARMER_INACTIVE", "This farmer is already inactive.", nil)
	// ErrBankAccountNotFound is returned when a bank account does not exist for the farmer.
	ErrBankAccountNotFound = httpx.NewError(http.StatusNotFound, "BANK_ACCOUNT_NOT_FOUND", "Bank account not found.", nil)
	// ErrBankAccountExists is returned when the farmer already has this bank account.
	ErrBankAccountExists = httpx.NewError(http.StatusConflict, "BANK_ACCOUNT_EXISTS", "This bank account is already registered for this farmer.", nil)
	// ErrBankAccountAlreadyVerified is returned when verifying an account that is already verified.
	ErrBankAccountAlreadyVerified = httpx.NewError(http.StatusConflict, "BANK_ACCOUNT_ALREADY_VERIFIED", "This bank account is already verified.", nil)
)

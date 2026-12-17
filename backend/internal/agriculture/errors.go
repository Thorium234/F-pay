package agriculture

import (
	"net/http"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

var (
	ErrLocationNotFound      = httpx.NewError(http.StatusNotFound, "LOCATION_NOT_FOUND", "Location not found.", nil)
	ErrLocationCodeExists    = httpx.NewError(http.StatusConflict, "LOCATION_CODE_EXISTS", "A location with this code already exists in this company.", nil)
	ErrLocationInactive      = httpx.NewError(http.StatusConflict, "LOCATION_INACTIVE", "This location is already inactive.", nil)
	ErrParentLocationInvalid = httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Validation failed.", map[string]string{"parent_id": "Parent location must be another active location in this company."})
	ErrSectorNotFound        = httpx.NewError(http.StatusNotFound, "SECTOR_NOT_FOUND", "Sector not found.", nil)
	ErrSectorAlreadyEnabled  = httpx.NewError(http.StatusConflict, "SECTOR_ALREADY_ENABLED", "This sector is already enabled for this company.", nil)
	ErrSectorNotEnabled      = httpx.NewError(http.StatusConflict, "SECTOR_NOT_ENABLED", "Enable this sector for the company before configuring its crops.", nil)
	ErrCropNotFound          = httpx.NewError(http.StatusNotFound, "CROP_NOT_FOUND", "Crop not found.", nil)
	ErrCropAlreadyConfigured = httpx.NewError(http.StatusConflict, "CROP_ALREADY_CONFIGURED", "This crop is already configured for this company.", nil)
)

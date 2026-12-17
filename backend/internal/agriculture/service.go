package agriculture

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// BeginFunc starts a database transaction.
type BeginFunc func(ctx context.Context) (pgx.Tx, error)

// Service contains agricultural setup business rules.
type Service struct {
	repo  *Repository
	begin BeginFunc
	now   func() time.Time
}

// NewService creates the agriculture service.
func NewService(repo *Repository, begin BeginFunc) *Service {
	return &Service{repo: repo, begin: begin, now: time.Now}
}

// EnableSectorInput enables a supported sector for the current company.
type EnableSectorInput struct {
	CompanyID string
	ActorID   string
	RequestID string
	SectorID  string
}

// ConfigureCropInput configures a catalog crop for the current company.
type ConfigureCropInput struct {
	CompanyID     string
	ActorID       string
	RequestID     string
	CropID        string
	LocalName     string
	UnitOfMeasure string
}

// CreateLocationInput creates a company location.
type CreateLocationInput struct {
	CompanyID    string
	ActorID      string
	RequestID    string
	Code         string
	Name         string
	LocationType string
	ParentID     string
	County       string
	Address      string
}

// UpdateLocationInput changes company location fields.
type UpdateLocationInput struct {
	CompanyID    string
	ActorID      string
	RequestID    string
	ID           string
	Code         *string
	Name         *string
	LocationType *string
	ParentID     *string
	County       *string
	Address      *string
}

func requiredText(details map[string]string, field, raw string, max int) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		details[field] = "This field is required."
		return ""
	}
	if utf8.RuneCountInString(v) > max {
		details[field] = fmt.Sprintf("Must be %d characters or fewer.", max)
		return ""
	}
	return v
}

func optionalText(details map[string]string, field, raw string, max int) *string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil
	}
	if utf8.RuneCountInString(v) > max {
		details[field] = fmt.Sprintf("Must be %d characters or fewer.", max)
		return nil
	}
	return &v
}

func validUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

// ListSectors returns supported sectors and whether the company enabled each.
func (s *Service) ListSectors(ctx context.Context, companyID string) ([]Sector, error) {
	items, err := s.repo.ListSectors(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Sector{}
	}
	return items, nil
}

// ListCrops returns the supported crop catalog for a company.
func (s *Service) ListCrops(ctx context.Context, companyID, sectorID string) ([]CropCatalogItem, error) {
	sectorID = strings.TrimSpace(sectorID)
	if sectorID != "" {
		if !validUUID(sectorID) {
			return nil, httpx.Validation(map[string]string{"sector_id": "Sector ID is invalid."})
		}
		exists, err := s.repo.SectorExists(ctx, nil, sectorID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrSectorNotFound
		}
	}
	items, err := s.repo.ListCrops(ctx, companyID, sectorID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CropCatalogItem{}
	}
	return items, nil
}

// EnableSector enables a supported sector for the company.
func (s *Service) EnableSector(ctx context.Context, in EnableSectorInput) (Sector, error) {
	sectorID := strings.TrimSpace(in.SectorID)
	if sectorID == "" {
		return Sector{}, httpx.Validation(map[string]string{"sector_id": "Sector is required."})
	}
	if !validUUID(sectorID) {
		return Sector{}, httpx.Validation(map[string]string{"sector_id": "Sector ID is invalid."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Sector{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exists, err := s.repo.SectorExists(ctx, tx, sectorID)
	if err != nil {
		return Sector{}, err
	}
	if !exists {
		return Sector{}, ErrSectorNotFound
	}
	if err := s.repo.EnableCompanySector(ctx, tx, in.CompanyID, sectorID, in.ActorID); err != nil {
		return Sector{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "COMPANY_SECTOR_ENABLED",
		EntityType: "company_sectors",
		EntityID:   &sectorID,
		Next:       map[string]any{"sector_id": sectorID},
		RequestID:  in.RequestID,
	}); err != nil {
		return Sector{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Sector{}, err
	}
	sectors, err := s.repo.ListSectors(ctx, in.CompanyID)
	if err == nil {
		for _, item := range sectors {
			if item.ID == sectorID {
				return item, nil
			}
		}
	}
	return Sector{ID: sectorID, Enabled: true}, nil
}

// ListCompanySectors returns the sectors enabled for the company.
func (s *Service) ListCompanySectors(ctx context.Context, companyID string) ([]CompanySector, error) {
	items, err := s.repo.ListCompanySectors(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CompanySector{}
	}
	return items, nil
}

// ConfigureCrop configures a catalog crop for the company after its sector is enabled.
func (s *Service) ConfigureCrop(ctx context.Context, in ConfigureCropInput) (CompanyCrop, error) {
	cropID := strings.TrimSpace(in.CropID)
	if cropID == "" {
		return CompanyCrop{}, httpx.Validation(map[string]string{"crop_id": "Crop is required."})
	}
	if !validUUID(cropID) {
		return CompanyCrop{}, httpx.Validation(map[string]string{"crop_id": "Crop ID is invalid."})
	}
	details := map[string]string{}
	localName := optionalText(details, "local_name", in.LocalName, 150)
	unit := strings.ToUpper(strings.TrimSpace(in.UnitOfMeasure))
	if unit != "" && utf8.RuneCountInString(unit) > 20 {
		details["unit_of_measure"] = "Unit must be 20 characters or fewer."
	}
	if len(details) > 0 {
		return CompanyCrop{}, httpx.Validation(details)
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return CompanyCrop{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	catalog, err := s.repo.GetCropCatalog(ctx, tx, cropID)
	if err != nil {
		return CompanyCrop{}, err
	}
	enabled, err := s.repo.SectorEnabled(ctx, tx, in.CompanyID, catalog.SectorID)
	if err != nil {
		return CompanyCrop{}, err
	}
	if !enabled {
		return CompanyCrop{}, ErrSectorNotEnabled
	}
	if unit == "" {
		unit = catalog.DefaultUnit
	}
	created, err := s.repo.InsertCompanyCrop(ctx, tx, in.CompanyID, catalog.SectorID, cropID, localName, unit, in.ActorID)
	if err != nil {
		return CompanyCrop{}, err
	}
	next := map[string]any{
		"company_crop_id": created.ID,
		"crop_id":         created.CropID,
		"local_name":      created.LocalName,
		"unit_of_measure": created.UnitOfMeasure,
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "COMPANY_CROP_CONFIGURED",
		EntityType: "company_crops",
		EntityID:   &created.ID,
		Next:       next,
		RequestID:  in.RequestID,
	}); err != nil {
		return CompanyCrop{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CompanyCrop{}, err
	}
	return created, nil
}

// ListCompanyCrops returns crops configured by the company.
func (s *Service) ListCompanyCrops(ctx context.Context, companyID string) ([]CompanyCrop, error) {
	items, err := s.repo.ListCompanyCrops(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CompanyCrop{}
	}
	return items, nil
}

func locationAuditView(l Location) map[string]any {
	return map[string]any{
		"location_id":   l.ID,
		"parent_id":     l.ParentID,
		"code":          l.Code,
		"name":          l.Name,
		"location_type": l.LocationType,
		"county":        l.County,
		"address":       l.Address,
		"is_active":     l.IsActive,
	}
}

// ListLocations returns company locations. onlyActive limits the list to active locations.
func (s *Service) ListLocations(ctx context.Context, companyID string, onlyActive bool) ([]Location, error) {
	items, err := s.repo.ListLocations(ctx, companyID, onlyActive)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Location{}
	}
	return items, nil
}

// GetLocation returns one company location.
func (s *Service) GetLocation(ctx context.Context, companyID, id string) (Location, error) {
	if !validUUID(id) {
		return Location{}, httpx.Validation(map[string]string{"id": "Location ID is invalid."})
	}
	return s.repo.GetLocation(ctx, nil, companyID, id, false)
}

// CreateLocation creates a company location.
func (s *Service) CreateLocation(ctx context.Context, in CreateLocationInput) (Location, error) {
	details := map[string]string{}
	code := requiredText(details, "code", in.Code, 50)
	name := requiredText(details, "name", in.Name, 150)
	locationType := strings.ToUpper(strings.TrimSpace(in.LocationType))
	if locationType == "" {
		locationType = LocationCollectionCenter
	}
	if !ValidLocationType(locationType) {
		details["location_type"] = "Location type must be FACTORY, COLLECTION_CENTER, HEADQUARTERS or OTHER."
	}
	parentID := strings.TrimSpace(in.ParentID)
	if parentID != "" && !validUUID(parentID) {
		details["parent_id"] = "Parent location ID is invalid."
	}
	county := optionalText(details, "county", in.County, 100)
	addressText := strings.TrimSpace(in.Address)
	if utf8.RuneCountInString(addressText) > 500 {
		details["address"] = "Address must be 500 characters or fewer."
	}
	if len(details) > 0 {
		return Location{}, httpx.Validation(details)
	}
	var parent *string
	if parentID != "" {
		parent = &parentID
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Location{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if parent != nil {
		ok, err := s.repo.ValidParentLocation(ctx, tx, in.CompanyID, *parent, "")
		if err != nil {
			return Location{}, err
		}
		if !ok {
			return Location{}, ErrParentLocationInvalid
		}
	}
	var address *string
	if addressText != "" {
		address = &addressText
	}
	created, err := s.repo.InsertLocation(ctx, tx, Location{
		CompanyID:    in.CompanyID,
		ParentID:     parent,
		Code:         code,
		Name:         name,
		LocationType: locationType,
		County:       county,
		Address:      address,
	}, in.ActorID)
	if err != nil {
		return Location{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "LOCATION_CREATED",
		EntityType: "company_locations",
		EntityID:   &created.ID,
		Next:       locationAuditView(created),
		RequestID:  in.RequestID,
	}); err != nil {
		return Location{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Location{}, err
	}
	return created, nil
}

// UpdateLocation changes location details.
func (s *Service) UpdateLocation(ctx context.Context, in UpdateLocationInput) (Location, error) {
	if !validUUID(in.ID) {
		return Location{}, httpx.Validation(map[string]string{"id": "Location ID is invalid."})
	}
	if in.Code == nil && in.Name == nil && in.LocationType == nil && in.ParentID == nil && in.County == nil && in.Address == nil {
		return Location{}, httpx.Validation(map[string]string{"body": "Provide at least one field to update."})
	}
	details := map[string]string{}
	var code, name, locationType string
	if in.Code != nil {
		code = requiredText(details, "code", *in.Code, 50)
	}
	if in.Name != nil {
		name = requiredText(details, "name", *in.Name, 150)
	}
	if in.LocationType != nil {
		locationType = strings.ToUpper(strings.TrimSpace(*in.LocationType))
		if !ValidLocationType(locationType) {
			details["location_type"] = "Location type must be FACTORY, COLLECTION_CENTER, HEADQUARTERS or OTHER."
		}
	}
	var parent *string
	parentSpecified := false
	if in.ParentID != nil {
		parentSpecified = true
		p := strings.TrimSpace(*in.ParentID)
		if p != "" {
			if !validUUID(p) {
				details["parent_id"] = "Parent location ID is invalid."
			} else {
				parent = &p
			}
		}
	}
	var county, address *string
	if in.County != nil {
		county = optionalText(details, "county", *in.County, 100)
	}
	if in.Address != nil {
		a := strings.TrimSpace(*in.Address)
		if utf8.RuneCountInString(a) > 500 {
			details["address"] = "Address must be 500 characters or fewer."
		} else if a != "" {
			address = &a
		}
	}
	if len(details) > 0 {
		return Location{}, httpx.Validation(details)
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Location{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	previous, err := s.repo.GetLocation(ctx, tx, in.CompanyID, in.ID, true)
	if err != nil {
		return Location{}, err
	}
	updated := previous
	if in.Code != nil {
		updated.Code = code
	}
	if in.Name != nil {
		updated.Name = name
	}
	if in.LocationType != nil {
		updated.LocationType = locationType
	}
	if in.County != nil {
		updated.County = county
	}
	if in.Address != nil {
		updated.Address = address
	}
	if parentSpecified {
		if parent != nil {
			if *parent == in.ID {
				return Location{}, ErrParentLocationInvalid
			}
			ok, err := s.repo.ValidParentLocation(ctx, tx, in.CompanyID, *parent, in.ID)
			if err != nil {
				return Location{}, err
			}
			if !ok {
				return Location{}, ErrParentLocationInvalid
			}
		}
		updated.ParentID = parent
	}
	saved, err := s.repo.UpdateLocation(ctx, tx, updated)
	if err != nil {
		return Location{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "LOCATION_UPDATED",
		EntityType: "company_locations",
		EntityID:   &saved.ID,
		Previous:   locationAuditView(previous),
		Next:       locationAuditView(saved),
		RequestID:  in.RequestID,
	}); err != nil {
		return Location{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Location{}, err
	}
	return saved, nil
}

// DeactivateLocation marks a company location inactive.
func (s *Service) DeactivateLocation(ctx context.Context, companyID, actorID, requestID, id string) (Location, error) {
	if !validUUID(id) {
		return Location{}, httpx.Validation(map[string]string{"id": "Location ID is invalid."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Location{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	previous, err := s.repo.GetLocation(ctx, tx, companyID, id, true)
	if err != nil {
		return Location{}, err
	}
	if !previous.IsActive {
		return Location{}, ErrLocationInactive
	}
	saved, err := s.repo.DeactivateLocation(ctx, tx, companyID, id)
	if err != nil {
		return Location{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &actorID,
		Action:     "LOCATION_DEACTIVATED",
		EntityType: "company_locations",
		EntityID:   &saved.ID,
		Previous:   locationAuditView(previous),
		Next:       locationAuditView(saved),
		RequestID:  requestID,
	}); err != nil {
		return Location{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Location{}, err
	}
	return saved, nil
}

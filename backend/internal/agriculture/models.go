// Package agriculture implements company setup for sectors, crops and locations.
package agriculture

import "time"

// Location types.
const (
	LocationFactory          = "FACTORY"
	LocationCollectionCenter = "COLLECTION_CENTER"
	LocationHeadquarters     = "HEADQUARTERS"
	LocationOther            = "OTHER"
)

// ValidLocationType reports whether t is a supported location type.
func ValidLocationType(t string) bool {
	switch t {
	case LocationFactory, LocationCollectionCenter, LocationHeadquarters, LocationOther:
		return true
	default:
		return false
	}
}

// Sector is a supported agricultural sector.
type Sector struct {
	ID      string
	Code    string
	Name    string
	Enabled bool
}

// CropCatalogItem is a crop in the supported catalog.
type CropCatalogItem struct {
	ID          string
	SectorID    string
	SectorCode  string
	SectorName  string
	Code        string
	Name        string
	DefaultUnit string
	Enabled     bool
}

// CompanySector is a sector enabled for a company.
type CompanySector struct {
	SectorID  string
	Code      string
	Name      string
	CreatedAt time.Time
}

// CompanyCrop is a crop configured for a company.
type CompanyCrop struct {
	ID            string
	CropID        string
	SectorID      string
	SectorCode    string
	Code          string
	Name          string
	LocalName     *string
	UnitOfMeasure string
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Location is a company operating location such as a factory or collection center.
type Location struct {
	ID           string
	CompanyID    string
	ParentID     *string
	Code         string
	Name         string
	LocationType string
	County       *string
	Address      *string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

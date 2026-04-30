package common

import "errors"

var (
	// Repository / DB errors
	ErrNotFound      = errors.New("repository: not found")
	ErrAlreadyExists = errors.New("repository: already exists")
	ErrConflict      = errors.New("repository: conflict")

	// Generic validation errors
	ErrNilValue        = errors.New("value is nil")
	ErrInvalidID       = errors.New("invalid id")
	ErrInvalidLimit    = errors.New("invalid limit")
	ErrInvalidOffset   = errors.New("invalid offset")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrRequiredField   = errors.New("required field is missing")

	// Domain validation errors
	ErrNameRequired           = errors.New("name is required")
	ErrAuthorIDInvalid        = errors.New("invalid author id")
	ErrCreatedByInvalid       = errors.New("invalid created_by")
	ErrEventDateRequired      = errors.New("event date is required")
	ErrRentDateRequired       = errors.New("rent date is required")
	ErrPopulationNegative     = errors.New("population cannot be negative")
	ErrPriceNegative          = errors.New("price cannot be negative")
	ErrDepositNegative        = errors.New("deposit cannot be negative")
	ErrQuantityMustBePositive = errors.New("quantity must be greater than zero")
	ErrAreaMustBePositive     = errors.New("area must be greater than zero")
	ErrCapacityMustBePositive = errors.New("capacity must be greater than zero")
	ErrEffectiveFromRequired  = errors.New("effective_from is required")
	ErrChangedByInvalid       = errors.New("invalid changed_by")

	// Event-specific
	ErrEventNil       = errors.New("event is nil")
	ErrEventIDInvalid = errors.New("invalid event id")

	// Ingredient-specific
	ErrIngredientNil       = errors.New("ingredient is nil")
	ErrIngredientIDInvalid = errors.New("invalid ingredient id")

	// Menu-specific
	ErrMenuItemNil                 = errors.New("menu item is nil")
	ErrMenuItemIDInvalid           = errors.New("invalid menu item id")
	ErrMenuItemTypeRequired        = errors.New("menu item type is required")
	ErrMenuItemIngredientNil       = errors.New("menu item ingredient is nil")
	ErrMenuItemIngredientIDInvalid = errors.New("invalid menu item ingredient id")
	ErrMenuCategoryIDInvalid       = errors.New("menu category id invalid")
	ErrMenuCategoryNil             = errors.New("menu category is nil")

	// Venue-specific
	ErrVenueNil             = errors.New("venue is nil")
	ErrVenueIDInvalid       = errors.New("invalid venue id")
	ErrVenueAddressRequired = errors.New("venue address is required")
	ErrVenuePriceNil        = errors.New("venue price is nil")
	ErrEventVenueNil        = errors.New("event venue is nil")
	ErrEventVenueIDInvalid  = errors.New("invalid event venue id")

	// Equipment-specific
	ErrEquipmentNil                 = errors.New("equipment is nil")
	ErrEquipmentIDInvalid           = errors.New("invalid equipment id")
	ErrVenueEquipmentNil            = errors.New("venue equipment is nil")
	ErrVenueEquipmentIDInvalid      = errors.New("invalid venue equipment id")
	ErrVenueEquipmentPriceNil       = errors.New("venue equipment price is nil")
	ErrEventVenueEquipmentNil       = errors.New("event venue equipment is nil")
	ErrEventVenueEquipmentIDInvalid = errors.New("invalid event venue equipment id")
)

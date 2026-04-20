package menu

import (
	"context"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

type Service struct {
	ingredientRepo         IngredientRepository
	menuItemRepo           MenuItemRepository
	menuItemIngredientRepo MenuItemIngredientRepository
	log                    *logger.Logger
}

func NewService(
	ingredientRepo IngredientRepository,
	menuItemRepo MenuItemRepository,
	menuItemIngredientRepo MenuItemIngredientRepository,
	log *logger.Logger,
) *Service {
	return &Service{
		ingredientRepo:         ingredientRepo,
		menuItemRepo:           menuItemRepo,
		menuItemIngredientRepo: menuItemIngredientRepo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "menu"),
	}
}

func (s *Service) CreateIngredient(ctx context.Context, item *Ingredient) error {
	if item == nil {
		return common.ErrIngredientNil
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.CreatedBy <= 0 {
		return common.ErrCreatedByInvalid
	}
	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	s.log.WithField("ingredient_name", item.Name).Info("service create ingredient")
	return s.ingredientRepo.CreateIngredient(ctx, item)
}

func (s *Service) GetIngredientByID(ctx context.Context, id int64) (*Ingredient, error) {
	if id <= 0 {
		return nil, common.ErrIngredientIDInvalid
	}
	return s.ingredientRepo.GetIngredientByID(ctx, id)
}

func (s *Service) ListIngredients(ctx context.Context, limit, offset int) ([]*Ingredient, error) {
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}
	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}
	return s.ingredientRepo.ListIngredients(ctx, limit, offset)
}

func (s *Service) UpdateIngredient(ctx context.Context, item *Ingredient) error {
	if item == nil {
		return common.ErrIngredientNil
	}
	if item.ID <= 0 {
		return common.ErrIngredientIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	s.log.WithField("ingredient_id", item.ID).Info("service update ingredient")
	return s.ingredientRepo.UpdateIngredient(ctx, item)
}

func (s *Service) DeleteIngredient(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrIngredientIDInvalid
	}

	s.log.WithField("ingredient_id", id).Info("service delete ingredient")
	return s.ingredientRepo.DeleteIngredient(ctx, id)
}

func (s *Service) CreateMenuItem(ctx context.Context, item *MenuItem) error {
	if item == nil {
		return common.ErrMenuItemNil
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if item.CreatedBy <= 0 {
		return common.ErrCreatedByInvalid
	}
	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	s.log.WithField("menu_item_name", item.Name).Info("service create menu item")
	return s.menuItemRepo.CreateMenuItem(ctx, item)
}

func (s *Service) GetMenuItemByID(ctx context.Context, id int64) (*MenuItem, error) {
	if id <= 0 {
		return nil, common.ErrMenuItemIDInvalid
	}
	return s.menuItemRepo.GetMenuItemByID(ctx, id)
}

func (s *Service) ListMenuItems(ctx context.Context, limit, offset int) ([]*MenuItem, error) {
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}
	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}
	return s.menuItemRepo.ListMenuItems(ctx, limit, offset)
}

func (s *Service) UpdateMenuItem(ctx context.Context, item *MenuItem) error {
	if item == nil {
		return common.ErrMenuItemNil
	}
	if item.ID <= 0 {
		return common.ErrMenuItemIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	s.log.WithField("menu_item_id", item.ID).Info("service update menu item")
	return s.menuItemRepo.UpdateMenuItem(ctx, item)
}

func (s *Service) DeleteMenuItem(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrMenuItemIDInvalid
	}

	s.log.WithField("menu_item_id", id).Info("service delete menu item")
	return s.menuItemRepo.DeleteMenuItem(ctx, id)
}

func (s *Service) AddMenuItemIngredient(ctx context.Context, item *MenuItemIngredient) error {
	if item == nil {
		return common.ErrMenuItemIngredientNil
	}
	if item.MenuItemID <= 0 {
		return common.ErrMenuItemIDInvalid
	}
	if item.IngredientID <= 0 {
		return common.ErrIngredientIDInvalid
	}
	if item.Quantity <= 0 {
		return common.ErrQuantityMustBePositive
	}

	s.log.WithField("menu_item_id", item.MenuItemID).Info("service add menu item ingredient")
	return s.menuItemIngredientRepo.AddMenuItemIngredient(ctx, item)
}

func (s *Service) ListMenuItemIngredients(ctx context.Context, menuItemID int64) ([]*MenuItemIngredient, error) {
	if menuItemID <= 0 {
		return nil, common.ErrMenuItemIDInvalid
	}
	return s.menuItemIngredientRepo.ListMenuItemIngredients(ctx, menuItemID)
}

func (s *Service) DeleteMenuItemIngredient(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrMenuItemIngredientIDInvalid
	}

	s.log.WithField("menu_item_ingredient_id", id).Info("service delete menu item ingredient")
	return s.menuItemIngredientRepo.DeleteMenuItemIngredient(ctx, id)
}

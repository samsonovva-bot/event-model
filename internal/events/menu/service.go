package menu

import (
	"context"
	"errors"
	"github.com/jackc/pgconn"
	"myapp/internal/events/common"
	"myapp/pkg/logger"
	"strings"
	"unicode"
)

type Service struct {
	ingredientRepo         IngredientRepository
	menuCategoryRepo       MenuCategoryRepository
	menuItemRepo           MenuItemRepository
	menuItemIngredientRepo MenuItemIngredientRepository
	log                    *logger.Logger
}

type RecipeIngredientInput struct {
	IngredientID    int64
	IngredientName  string
	IngredientUnit  string
	PackageQuantity float64
	PackagePrice    float64
	ProductURL      string
	Quantity        float64
}

func NewService(
	ingredientRepo IngredientRepository,
	menuCategoryRepo MenuCategoryRepository,
	menuItemRepo MenuItemRepository,
	menuItemIngredientRepo MenuItemIngredientRepository,
	log *logger.Logger,
) *Service {
	return &Service{
		ingredientRepo:         ingredientRepo,
		menuCategoryRepo:       menuCategoryRepo,
		menuItemRepo:           menuItemRepo,
		menuItemIngredientRepo: menuItemIngredientRepo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "menu"),
	}
}

func (s *Service) CreateMenuCategory(ctx context.Context, category *MenuCategory) error {
	if category == nil {
		return common.ErrMenuCategoryNil
	}

	category.Name = normalizeCategoryName(category.Name)
	if category.Name == "" {
		return common.ErrNameRequired
	}

	if category.Slug == "" {
		category.Slug = makeCategorySlug(category.Name)
	}
	if category.Slug == "" {
		return common.ErrNameRequired
	}

	if !category.Is_active {
		category.Is_active = true
	}

	s.log.WithField("menu_category_name", category.Name).Info("service create menu category")
	return s.menuCategoryRepo.CreateMenuCategory(ctx, category)
}

func (s *Service) GetMenuCategoryByID(ctx context.Context, id int64) (*MenuCategory, error) {
	if id <= 0 {
		return nil, common.ErrMenuCategoryIDInvalid
	}

	return s.menuCategoryRepo.GetMenuCategoryByID(ctx, id)
}

func (s *Service) ListMenuCategories(ctx context.Context, limit, offset int) ([]*MenuCategory, error) {
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}

	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}

	return s.menuCategoryRepo.ListMenuCategories(ctx, limit, offset)
}

func (s *Service) UpdateMenuCategory(ctx context.Context, category *MenuCategory) error {
	if category == nil {
		return common.ErrMenuCategoryNil
	}

	if category.ID <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	category.Name = normalizeCategoryName(category.Name)
	if category.Name == "" {
		return common.ErrNameRequired
	}

	if category.Slug == "" {
		category.Slug = makeCategorySlug(category.Name)
	}
	if category.Slug == "" {
		return common.ErrNameRequired
	}

	s.log.WithField("menu_category_id", category.ID).Info("service update menu category")
	return s.menuCategoryRepo.UpdateMenuCategory(ctx, category)
}

func (s *Service) DeleteMenuCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	s.log.WithField("menu_category_id", id).Info("service delete menu category")
	return s.menuCategoryRepo.DeleteMenuCategory(ctx, id)
}

func (s *Service) GetOrCreateMenuCategory(ctx context.Context, name string) (*MenuCategory, error) {
	name = normalizeCategoryName(name)
	if name == "" {
		return nil, common.ErrNameRequired
	}

	slug := makeCategorySlug(name)
	if slug == "" {
		return nil, common.ErrNameRequired
	}

	existing, err := s.menuCategoryRepo.GetMenuCategoryByName(ctx, name)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, common.ErrNotFound) {
		return nil, err
	}

	existing, err = s.menuCategoryRepo.GetMenuCategoryBySlug(ctx, slug)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, common.ErrNotFound) {
		return nil, err
	}

	category := &MenuCategory{
		Name:      name,
		Slug:      slug,
		Is_active: true,
	}

	if err := s.menuCategoryRepo.CreateMenuCategory(ctx, category); err != nil {
		existing, getErr := s.menuCategoryRepo.GetMenuCategoryByName(ctx, name)
		if getErr == nil {
			return existing, nil
		}
		existing, getErr = s.menuCategoryRepo.GetMenuCategoryBySlug(ctx, slug)
		if getErr == nil {
			return existing, nil
		}
		return nil, err
	}

	s.log.WithField("menu_category_name", category.Name).Info("service get or create menu category")
	return category, nil
}

func normalizeCategoryName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Join(strings.Fields(name), " ")
	return name
}

func makeCategorySlug(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))

	var b strings.Builder
	prevDash := false

	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			prevDash = false
		case unicode.IsSpace(r) || r == '-' || r == '_':
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}

	slug := strings.Trim(b.String(), "-")
	return slug
}

func normalizeMenuItemType(itemType string) string {
	return strings.ToLower(strings.TrimSpace(itemType))
}

func isValidMenuItemType(itemType string) bool {
	switch normalizeMenuItemType(itemType) {
	case "recipe", "purchased":
		return true
	default:
		return false
	}
}

func normalizeOptionalString(v *string) *string {
	if v == nil {
		return nil
	}

	s := strings.TrimSpace(*v)
	if s == "" {
		return nil
	}

	return &s
}

func (s *Service) CreateIngredient(ctx context.Context, item *Ingredient) error {
	if item == nil {
		return common.ErrIngredientNil
	}

	item.Name = normalizeIngredientName(item.Name)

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

func (s *Service) GetIngredientByName(ctx context.Context, name string) (*Ingredient, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, common.ErrNameRequired
	}
	return s.ingredientRepo.GetIngredientByName(ctx, name)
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

	item.Name = normalizeIngredientName(item.Name)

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

	err := s.ingredientRepo.DeleteIngredient(ctx, id)
	if err == nil {
		return nil
	}

	if isForeignKeyViolation(err) {
		return errors.New("Ингредиент нельзя удалить: он уже используется в одной или нескольких позициях меню")
	}

	return err
}

func (s *Service) CreateMenuItem(ctx context.Context, item *MenuItem) error {
	if item == nil {
		return common.ErrMenuItemNil
	}

	item.Name = strings.TrimSpace(item.Name)
	item.ItemType = normalizeMenuItemType(item.ItemType)
	item.Unit = strings.TrimSpace(item.Unit)
	item.Description = normalizeOptionalString(item.Description)
	item.ProductURL = normalizeOptionalString(item.ProductURL)
	item.RecipeText = normalizeOptionalString(item.RecipeText)

	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if !isValidMenuItemType(item.ItemType) {
		return errors.New("item_type must be either recipe or purchased")
	}
	if item.CreatedBy <= 0 {
		return common.ErrCreatedByInvalid
	}
	if item.CategoryID <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	if item.ItemType == "purchased" {
		item.RecipeText = nil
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
	if s == nil {
		return nil, errors.New("menu service is nil")
	}
	if s.menuItemRepo == nil {
		return nil, errors.New("menu item repo is nil")
	}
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

	item.Name = strings.TrimSpace(item.Name)
	item.ItemType = normalizeMenuItemType(item.ItemType)
	item.Unit = strings.TrimSpace(item.Unit)
	item.Description = normalizeOptionalString(item.Description)
	item.ProductURL = normalizeOptionalString(item.ProductURL)
	item.RecipeText = normalizeOptionalString(item.RecipeText)

	if item.ID <= 0 {
		return common.ErrMenuItemIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if !isValidMenuItemType(item.ItemType) {
		return errors.New("item_type must be either recipe or purchased")
	}
	if item.CategoryID <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	if item.ItemType == "purchased" {
		item.RecipeText = nil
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

func (s *Service) CreateMenuItemWithRecipe(ctx context.Context, item *MenuItem, inputs []*RecipeIngredientInput) error {
	if item == nil {
		return common.ErrMenuItemNil
	}

	item.Name = strings.TrimSpace(item.Name)
	item.ItemType = normalizeMenuItemType(item.ItemType)
	item.Unit = strings.TrimSpace(item.Unit)
	item.Description = normalizeOptionalString(item.Description)
	item.ProductURL = normalizeOptionalString(item.ProductURL)
	item.RecipeText = normalizeOptionalString(item.RecipeText)

	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if !isValidMenuItemType(item.ItemType) {
		return errors.New("item_type must be either recipe or purchased")
	}
	if item.CreatedBy <= 0 {
		return common.ErrCreatedByInvalid
	}
	if item.CategoryID <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	var ingredients []*MenuItemIngredient

	if item.ItemType == "recipe" {
		if item.RecipeText == nil {
			return errors.New("recipe_text is required for recipe items")
		}
		if len(inputs) == 0 {
			return errors.New("at least one ingredient is required for recipe items")
		}

		resolvedIngredients := make([]*MenuItemIngredient, 0, len(inputs))

		for _, input := range inputs {
			if input == nil {
				return errors.New("ingredient is required")
			}
			if input.Quantity <= 0 {
				return common.ErrQuantityMustBePositive
			}

			if input.IngredientID > 0 {
				resolvedIngredients = append(resolvedIngredients, &MenuItemIngredient{
					IngredientID: input.IngredientID,
					Quantity:     input.Quantity,
				})
				continue
			}

			name := strings.TrimSpace(input.IngredientName)
			unit := strings.TrimSpace(input.IngredientUnit)

			if name == "" {
				return errors.New("ingredient_name is required for new ingredients")
			}
			if unit == "" {
				unit = "pcs"
			}
			if input.PackageQuantity <= 0 {
				return errors.New("package_quantity is required for new ingredients")
			}
			if input.PackagePrice <= 0 {
				return errors.New("package_price is required for new ingredients")
			}

			existingIngredient, err := s.ingredientRepo.GetIngredientByName(ctx, name)
			if err != nil && !errors.Is(err, common.ErrNotFound) {
				return err
			}

			var ingredientID int64

			if existingIngredient != nil {
				ingredientID = existingIngredient.ID
			} else {
				newIngredient := &Ingredient{
					Name:            name,
					Unit:            unit,
					PackageQuantity: input.PackageQuantity,
					PackagePrice:    input.PackagePrice,
					CreatedBy:       item.CreatedBy,
					IsActive:        true,
					Status:          "pending_review",
				}

				if newIngredient.Unit == "" {
					newIngredient.Unit = "pcs"
				}

				if strings.TrimSpace(input.ProductURL) != "" {
					productURL := strings.TrimSpace(input.ProductURL)
					newIngredient.ProductURL = &productURL
				}

				if newIngredient.PackageQuantity > 0 && newIngredient.PackagePrice > 0 {
					newIngredient.CurrentPrice = newIngredient.PackagePrice / newIngredient.PackageQuantity
				}

				if err := s.ingredientRepo.CreateIngredient(ctx, newIngredient); err != nil {
					return err
				}

				ingredientID = newIngredient.ID
			}

			resolvedIngredients = append(resolvedIngredients, &MenuItemIngredient{
				IngredientID: ingredientID,
				Quantity:     input.Quantity,
			})
		}

		ingredients = resolvedIngredients
		price, err := s.calculateRecipeCurrentPrice(ctx, resolvedIngredients)
		if err != nil {
			return err
		}
		item.CurrentPrice = price
	}

	if item.ItemType == "purchased" {
		item.RecipeText = nil
		ingredients = nil
	}

	s.log.WithField("menu_item_name", item.Name).Info("service create menu item with recipe")
	return s.menuItemRepo.CreateMenuItemWithIngredients(ctx, item, ingredients)
}

func (s *Service) UpdateMenuItemWithRecipe(ctx context.Context, item *MenuItem, inputs []*RecipeIngredientInput) error {
	if item == nil {
		return common.ErrMenuItemNil
	}

	item.Name = strings.TrimSpace(item.Name)
	item.ItemType = normalizeMenuItemType(item.ItemType)
	item.Unit = strings.TrimSpace(item.Unit)
	item.Description = normalizeOptionalString(item.Description)
	item.ProductURL = normalizeOptionalString(item.ProductURL)
	item.RecipeText = normalizeOptionalString(item.RecipeText)

	if item.ID <= 0 {
		return common.ErrMenuItemIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.ItemType == "" {
		return common.ErrMenuItemTypeRequired
	}
	if !isValidMenuItemType(item.ItemType) {
		return errors.New("item_type must be either recipe or purchased")
	}
	if item.CategoryID <= 0 {
		return common.ErrMenuCategoryIDInvalid
	}

	if item.Unit == "" {
		item.Unit = "pcs"
	}
	if item.Status == "" {
		item.Status = "pending_review"
	}

	var ingredients []*MenuItemIngredient

	if item.ItemType == "recipe" {
		if item.RecipeText == nil {
			return errors.New("recipe_text is required for recipe items")
		}
		if len(inputs) == 0 {
			return errors.New("at least one ingredient is required for recipe items")
		}

		resolvedIngredients := make([]*MenuItemIngredient, 0, len(inputs))

		for _, input := range inputs {
			if input == nil {
				return errors.New("ingredient is required")
			}
			if input.Quantity <= 0 {
				return common.ErrQuantityMustBePositive
			}

			if input.IngredientID > 0 {
				resolvedIngredients = append(resolvedIngredients, &MenuItemIngredient{
					IngredientID: input.IngredientID,
					Quantity:     input.Quantity,
				})
				continue
			}

			name := strings.TrimSpace(input.IngredientName)
			unit := strings.TrimSpace(input.IngredientUnit)

			if name == "" {
				return errors.New("ingredient_name is required for new ingredients")
			}
			if unit == "" {
				unit = "pcs"
			}
			if input.PackageQuantity <= 0 {
				return errors.New("package_quantity is required for new ingredients")
			}
			if input.PackagePrice <= 0 {
				return errors.New("package_price is required for new ingredients")
			}

			existingIngredient, err := s.ingredientRepo.GetIngredientByName(ctx, name)
			if err != nil && !errors.Is(err, common.ErrNotFound) {
				return err
			}

			var ingredientID int64

			if existingIngredient != nil {
				ingredientID = existingIngredient.ID
			} else {
				newIngredient := &Ingredient{
					Name:         name,
					Unit:         unit,
					CurrentPrice: input.PackagePrice,
					ProductURL:   stringPtrOrNil(input.ProductURL),
					IsActive:     true,
					CreatedBy:    item.CreatedBy,
					Status:       "pending_review",
				}

				if err := s.ingredientRepo.CreateIngredient(ctx, newIngredient); err != nil {
					return err
				}

				ingredientID = newIngredient.ID
			}

			resolvedIngredients = append(resolvedIngredients, &MenuItemIngredient{
				IngredientID: ingredientID,
				Quantity:     input.Quantity,
			})
		}

		ingredients = resolvedIngredients
		price, err := s.calculateRecipeCurrentPrice(ctx, resolvedIngredients)
		if err != nil {
			return err
		}
		item.CurrentPrice = price
	}

	if item.ItemType == "purchased" {
		item.RecipeText = nil
		ingredients = nil
	}

	s.log.WithField("menu_item_id", item.ID).Info("service update menu item with recipe")
	return s.menuItemRepo.UpdateMenuItemWithIngredients(ctx, item, ingredients)
}

func stringPtrOrNil(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func (s *Service) calculateRecipeCurrentPrice(ctx context.Context, ingredients []*MenuItemIngredient) (float64, error) {
	var total float64
	for _, link := range ingredients {
		if link == nil {
			continue
		}
		if link.IngredientID <= 0 || link.Quantity <= 0 {
			return 0, common.ErrInvalidArgument
		}

		ingredient, err := s.ingredientRepo.GetIngredientByID(ctx, link.IngredientID)
		if err != nil {
			return 0, err
		}

		unitPrice := ingredient.CurrentPrice
		if unitPrice <= 0 && ingredient.PackageQuantity > 0 {
			unitPrice = ingredient.PackagePrice / ingredient.PackageQuantity
		}
		if unitPrice < 0 {
			return 0, common.ErrPriceNegative
		}

		total += link.Quantity * unitPrice
	}

	return total, nil
}

func (s *Service) BatchCreateMenuItems(ctx context.Context, items []*MenuItem) ([]*MenuItem, error) {
	if len(items) == 0 {
		return nil, errors.New("items list is empty")
	}

	createdItems := make([]*MenuItem, 0, len(items))

	for _, item := range items {
		if item == nil {
			return nil, common.ErrMenuItemNil
		}

		item.Name = strings.TrimSpace(item.Name)
		item.ItemType = normalizeMenuItemType(item.ItemType)
		item.Unit = strings.TrimSpace(item.Unit)
		item.Description = normalizeOptionalString(item.Description)
		item.ProductURL = normalizeOptionalString(item.ProductURL)

		if item.Name == "" {
			return nil, common.ErrNameRequired
		}
		if item.ItemType != "purchased" {
			return nil, errors.New("batch create only supports purchased items")
		}
		if item.CreatedBy <= 0 {
			return nil, common.ErrCreatedByInvalid
		}
		if item.CategoryID <= 0 {
			return nil, common.ErrMenuCategoryIDInvalid
		}

		if item.Unit == "" {
			item.Unit = "pcs"
		}
		if item.Status == "" {
			item.Status = "pending_review"
		}

		if err := s.menuItemRepo.CreateMenuItem(ctx, item); err != nil {
			return nil, err
		}

		createdItems = append(createdItems, item)
	}

	s.log.WithField("count", len(createdItems)).Info("service batch create menu items")
	return createdItems, nil
}

func normalizeIngredientName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Trim(name, `"`)
	name = strings.Trim(name, `'`)
	name = strings.Join(strings.Fields(name), " ")
	return name
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
}

func (s *Service) DeleteIngredients(ctx context.Context, ids []int64) (deletedIDs []int64, blockedIDs []int64, err error) {
	if len(ids) == 0 {
		return nil, nil, errors.New("не выбрано ни одного ингредиента")
	}

	for _, id := range ids {
		if id <= 0 {
			continue
		}

		delErr := s.ingredientRepo.DeleteIngredient(ctx, id)
		if delErr == nil {
			deletedIDs = append(deletedIDs, id)
			continue
		}

		if isForeignKeyViolation(delErr) {
			blockedIDs = append(blockedIDs, id)
			continue
		}

		return deletedIDs, blockedIDs, delErr
	}

	return deletedIDs, blockedIDs, nil
}

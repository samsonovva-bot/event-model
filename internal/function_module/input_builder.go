package functionmodule

import (
	"context"
	"errors"

	"myapp/internal/events/common"
	equipmentdomain "myapp/internal/events/equipment"
	eventdomain "myapp/internal/events/event"
	menudomain "myapp/internal/events/menu"
	venuedomain "myapp/internal/events/venue"
)

type EventReader interface {
	GetEventByID(ctx context.Context, id int64) (*eventdomain.Event, error)
	ListEventMenuItems(ctx context.Context, eventID int64) ([]*eventdomain.EventMenuItem, error)
	ListEventItemIngredientsByEventMenuItem(ctx context.Context, eventMenuItemID int64) ([]*eventdomain.EventItemIngredient, error)
}

type VenueReader interface {
	GetEventVenueByEventID(ctx context.Context, eventID int64) (*venuedomain.EventVenue, error)
}

type MenuReader interface {
	GetMenuItemByID(ctx context.Context, id int64) (*menudomain.MenuItem, error)
	GetMenuCategoryByID(ctx context.Context, id int64) (*menudomain.MenuCategory, error)
	ListMenuItemIngredients(ctx context.Context, menuItemID int64) ([]*menudomain.MenuItemIngredient, error)
	GetIngredientByID(ctx context.Context, id int64) (*menudomain.Ingredient, error)
}

type EquipmentReader interface {
	GetEquipmentByID(ctx context.Context, id int64) (*equipmentdomain.Equipment, error)
	ListEventVenueEquipment(ctx context.Context, eventVenueID int64) ([]*equipmentdomain.EventVenueEquipment, error)
}

type EventInputBuilder struct {
	events    EventReader
	venues    VenueReader
	menu      MenuReader
	equipment EquipmentReader
}

type BuildEventInputOptions struct {
	CategoryPlans   []CategoryPlanInput
	AdditionalCosts []AdditionalCostInput
}

func NewEventInputBuilder(events EventReader, venues VenueReader, menu MenuReader, equipment EquipmentReader) *EventInputBuilder {
	return &EventInputBuilder{
		events:    events,
		venues:    venues,
		menu:      menu,
		equipment: equipment,
	}
}

func (b *EventInputBuilder) BuildEventInput(ctx context.Context, eventID int64, options BuildEventInputOptions) (CalculationInput, error) {
	if eventID <= 0 {
		return CalculationInput{}, ErrEventIDInvalid
	}

	item, err := b.events.GetEventByID(ctx, eventID)
	if err != nil {
		return CalculationInput{}, err
	}

	eventVenue, err := b.venues.GetEventVenueByEventID(ctx, eventID)
	if err != nil {
		return CalculationInput{}, err
	}

	eventMenuItems, err := b.events.ListEventMenuItems(ctx, eventID)
	if err != nil {
		return CalculationInput{}, err
	}

	equipment, err := b.buildEquipmentInput(ctx, eventVenue.ID)
	if err != nil {
		return CalculationInput{}, err
	}

	menuItems, err := b.buildMenuInput(ctx, eventMenuItems)
	if err != nil {
		return CalculationInput{}, err
	}

	return CalculationInput{
		Population:       item.Population,
		TeamMembersCount: item.TeamCount,
		PricingMinGuests: item.PricingMinGuests,
		MenuItems:        menuItems,
		CategoryPlans:    options.CategoryPlans,
		Venue: VenueInput{
			PricePerHour: eventVenue.PricePerHourSnapshot,
			RentHours:    eventVenue.RentHours,
			Deposit:      eventVenue.DepositSnapshot,
			Equipment:    equipment,
		},
		AdditionalCosts: options.AdditionalCosts,
	}, nil
}

func (b *EventInputBuilder) CalculateEvent(ctx context.Context, eventID int64, options BuildEventInputOptions) (CalculationResult, error) {
	input, err := b.BuildEventInput(ctx, eventID, options)
	if err != nil {
		return CalculationResult{}, err
	}

	return CalculateEvent(input)
}

func (b *EventInputBuilder) buildMenuInput(ctx context.Context, eventMenuItems []*eventdomain.EventMenuItem) ([]MenuItemInput, error) {
	out := make([]MenuItemInput, 0, len(eventMenuItems))

	for _, eventMenuItem := range eventMenuItems {
		if eventMenuItem == nil {
			continue
		}

		menuItem, err := b.menu.GetMenuItemByID(ctx, eventMenuItem.MenuItemID)
		if err != nil {
			return nil, err
		}

		category, err := b.menu.GetMenuCategoryByID(ctx, menuItem.CategoryID)
		if err != nil {
			return nil, err
		}

		input := MenuItemInput{
			ID:              menuItem.ID,
			Name:            menuItem.Name,
			CategoryName:    category.Name,
			ItemType:        menuItem.ItemType,
			Unit:            menuItem.Unit,
			UnitPrice:       eventMenuItem.PlannedUnitPrice,
			ActualUnitPrice: actualUnitPriceFromEventMenuItem(eventMenuItem),
			LoveCoefficient: DefaultLoveCoefficient(category.Name, menuItem.Name),
			ManualQuantity:  manualQuantityFromEventMenuItem(eventMenuItem),
		}

		if input.UnitPrice <= 0 {
			input.UnitPrice = menuItem.CurrentPrice
		}

		if menuItem.ItemType == "recipe" {
			ingredients, err := b.buildRecipeIngredients(ctx, menuItem.ID, eventMenuItem.ID)
			if err != nil {
				return nil, err
			}
			input.Ingredients = ingredients
		}

		out = append(out, input)
	}

	return out, nil
}

func (b *EventInputBuilder) buildRecipeIngredients(ctx context.Context, menuItemID int64, eventMenuItemID int64) ([]RecipeIngredientInput, error) {
	links, err := b.menu.ListMenuItemIngredients(ctx, menuItemID)
	if err != nil {
		return nil, err
	}
	actuals, err := b.events.ListEventItemIngredientsByEventMenuItem(ctx, eventMenuItemID)
	if err != nil && !errors.Is(err, common.ErrNotFound) {
		return nil, err
	}
	actualByIngredientID := make(map[int64]*eventdomain.EventItemIngredient, len(actuals))
	for _, item := range actuals {
		if item != nil {
			actualByIngredientID[item.IngredientID] = item
		}
	}

	out := make([]RecipeIngredientInput, 0, len(links))
	for _, link := range links {
		if link == nil {
			continue
		}

		ingredient, err := b.menu.GetIngredientByID(ctx, link.IngredientID)
		if err != nil {
			return nil, err
		}

		input := RecipeIngredientInput{
			ID:              ingredient.ID,
			Name:            ingredient.Name,
			Unit:            ingredient.Unit,
			QuantityPerItem: link.Quantity,
			PackageQuantity: ingredient.PackageQuantity,
			PackagePrice:    ingredient.PackagePrice,
		}
		if actual := actualByIngredientID[ingredient.ID]; actual != nil && actual.ActualUnitPrice > 0 {
			value := actual.ActualUnitPrice
			input.ActualPackagePrice = &value
		}
		out = append(out, input)
	}

	return out, nil
}

func (b *EventInputBuilder) buildEquipmentInput(ctx context.Context, eventVenueID int64) ([]EquipmentInput, error) {
	if b.equipment == nil {
		return nil, nil
	}

	items, err := b.equipment.ListEventVenueEquipment(ctx, eventVenueID)
	if err != nil {
		return nil, err
	}

	out := make([]EquipmentInput, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		name := ""
		equipment, err := b.equipment.GetEquipmentByID(ctx, item.EquipmentID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return nil, err
		}
		if equipment != nil {
			name = equipment.Name
		}

		out = append(out, EquipmentInput{
			ID:       item.EquipmentID,
			Name:     name,
			Quantity: item.Quantity,
			Price:    item.PriceSnapshot,
		})
	}

	return out, nil
}

func manualQuantityFromEventMenuItem(item *eventdomain.EventMenuItem) *float64 {
	if item == nil || item.PlannedQuantity <= 0 {
		return nil
	}

	quantity := item.PlannedQuantity
	return &quantity
}

func actualUnitPriceFromEventMenuItem(item *eventdomain.EventMenuItem) *float64 {
	if item == nil || item.ActualUnitPrice <= 0 {
		return nil
	}

	value := item.ActualUnitPrice
	return &value
}

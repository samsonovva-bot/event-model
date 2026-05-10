package functionmodule

import (
	"context"
	"testing"
	"time"

	equipmentdomain "myapp/internal/events/equipment"
	eventdomain "myapp/internal/events/event"
	menudomain "myapp/internal/events/menu"
	venuedomain "myapp/internal/events/venue"
)

type fakeEventReader struct {
	event            *eventdomain.Event
	eventMenuItems   []*eventdomain.EventMenuItem
	eventIngredients []*eventdomain.EventItemIngredient
}

func (r fakeEventReader) GetEventByID(_ context.Context, _ int64) (*eventdomain.Event, error) {
	return r.event, nil
}

func (r fakeEventReader) ListEventMenuItems(_ context.Context, _ int64) ([]*eventdomain.EventMenuItem, error) {
	return r.eventMenuItems, nil
}

func (r fakeEventReader) ListEventItemIngredientsByEventMenuItem(_ context.Context, _ int64) ([]*eventdomain.EventItemIngredient, error) {
	return r.eventIngredients, nil
}

type fakeVenueReader struct {
	eventVenue *venuedomain.EventVenue
}

func (r fakeVenueReader) GetEventVenueByEventID(_ context.Context, _ int64) (*venuedomain.EventVenue, error) {
	return r.eventVenue, nil
}

type fakeMenuReader struct {
	items       map[int64]*menudomain.MenuItem
	categories  map[int64]*menudomain.MenuCategory
	links       map[int64][]*menudomain.MenuItemIngredient
	ingredients map[int64]*menudomain.Ingredient
}

func (r fakeMenuReader) GetMenuItemByID(_ context.Context, id int64) (*menudomain.MenuItem, error) {
	return r.items[id], nil
}

func (r fakeMenuReader) GetMenuCategoryByID(_ context.Context, id int64) (*menudomain.MenuCategory, error) {
	return r.categories[id], nil
}

func (r fakeMenuReader) ListMenuItemIngredients(_ context.Context, menuItemID int64) ([]*menudomain.MenuItemIngredient, error) {
	return r.links[menuItemID], nil
}

func (r fakeMenuReader) GetIngredientByID(_ context.Context, id int64) (*menudomain.Ingredient, error) {
	return r.ingredients[id], nil
}

type fakeEquipmentReader struct {
	items     []*equipmentdomain.EventVenueEquipment
	equipment map[int64]*equipmentdomain.Equipment
}

func (r fakeEquipmentReader) GetEquipmentByID(_ context.Context, id int64) (*equipmentdomain.Equipment, error) {
	return r.equipment[id], nil
}

func (r fakeEquipmentReader) ListEventVenueEquipment(_ context.Context, _ int64) ([]*equipmentdomain.EventVenueEquipment, error) {
	return r.items, nil
}

func TestEventInputBuilderBuildsCalculationInputFromDomainData(t *testing.T) {
	builder := NewEventInputBuilder(
		fakeEventReader{
			event: &eventdomain.Event{
				ID:         1,
				Name:       "Тестовое мероприятие",
				EventDate:  time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC),
				Population: 66,
				TeamCount:  5,
			},
			eventMenuItems: []*eventdomain.EventMenuItem{
				{
					EventID:          1,
					MenuItemID:       10,
					PlannedUnitPrice: 900,
				},
				{
					EventID:          1,
					MenuItemID:       11,
					PlannedUnitPrice: 1000,
				},
			},
		},
		fakeVenueReader{
			eventVenue: &venuedomain.EventVenue{
				ID:                   3,
				EventID:              1,
				VenueID:              2,
				RentHours:            5,
				PricePerHourSnapshot: 1000,
				DepositSnapshot:      15000,
			},
		},
		fakeMenuReader{
			items: map[int64]*menudomain.MenuItem{
				10: {ID: 10, Name: "пепперони", CategoryID: 1, ItemType: "purchased", Unit: "шт", CurrentPrice: 900},
				11: {ID: 11, Name: "карбонара", CategoryID: 1, ItemType: "purchased", Unit: "шт", CurrentPrice: 1000},
			},
			categories: map[int64]*menudomain.MenuCategory{
				1: {ID: 1, Name: "пицца"},
			},
		},
		fakeEquipmentReader{
			items: []*equipmentdomain.EventVenueEquipment{
				{EventVenueID: 3, EquipmentID: 5, Quantity: 2, PriceSnapshot: 500},
			},
			equipment: map[int64]*equipmentdomain.Equipment{
				5: {ID: 5, Name: "проектор"},
			},
		},
	)

	input, err := builder.BuildEventInput(context.Background(), 1, BuildEventInputOptions{
		AdditionalCosts: []AdditionalCostInput{{Name: "охрана", Amount: 10000}},
	})
	if err != nil {
		t.Fatalf("BuildEventInput returned error: %v", err)
	}

	if input.Population != 66 || input.TeamMembersCount != 5 {
		t.Fatalf("unexpected population/team: %d/%d", input.Population, input.TeamMembersCount)
	}
	if input.Venue.PricePerHour != 1000 || input.Venue.RentHours != 5 || input.Venue.Deposit != 15000 {
		t.Fatalf("unexpected venue input: %+v", input.Venue)
	}
	if len(input.Venue.Equipment) != 1 || input.Venue.Equipment[0].Name != "проектор" {
		t.Fatalf("unexpected equipment input: %+v", input.Venue.Equipment)
	}
	if len(input.MenuItems) != 2 {
		t.Fatalf("expected 2 menu items, got %d", len(input.MenuItems))
	}
	if input.MenuItems[0].LoveCoefficient != 7 {
		t.Fatalf("expected default pepperoni coefficient 7, got %.2f", input.MenuItems[0].LoveCoefficient)
	}
	if len(input.AdditionalCosts) != 1 || input.AdditionalCosts[0].Amount != 10000 {
		t.Fatalf("unexpected additional costs: %+v", input.AdditionalCosts)
	}
}

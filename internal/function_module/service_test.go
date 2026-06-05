package functionmodule

import (
	"errors"
	"math"
	"testing"
)

func TestCalculateEventRedistributesKnownCategoryBySelectedItems(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       66,
		TeamMembersCount: 5,
		MenuItems: []MenuItemInput{
			{Name: "пепперони", CategoryName: "пицца", UnitPrice: 900, LoveCoefficient: 7},
			{Name: "карбонара", CategoryName: "пицца", UnitPrice: 1000, LoveCoefficient: 5},
			{Name: "маргарита", CategoryName: "пицца", UnitPrice: 800, LoveCoefficient: 3},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if len(result.Menu.Categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(result.Menu.Categories))
	}

	category := result.Menu.Categories[0]
	if category.TotalQuantity != 33 {
		t.Fatalf("expected 33 pizzas, got %.2f", category.TotalQuantity)
	}

	if got := sumMenuQuantities(result.Menu.Items); got != 33 {
		t.Fatalf("expected balanced item quantities to sum to 33, got %.2f", got)
	}
}

func TestCalculateEventUsesAverageLoveCoefficientForNewKnownItem(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       66,
		TeamMembersCount: 5,
		MenuItems: []MenuItemInput{
			{Name: "пепперони", CategoryName: "пицца", UnitPrice: 900, LoveCoefficient: 7},
			{Name: "карбонара", CategoryName: "пицца", UnitPrice: 1000, LoveCoefficient: 5},
			{Name: "новая пицца", CategoryName: "пицца", UnitPrice: 950},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	item := findMenuItem(t, result.Menu.Items, "новая пицца")
	if item.LoveCoefficient != 6 {
		t.Fatalf("expected missing love coefficient to be average 6, got %.2f", item.LoveCoefficient)
	}

	if got := sumMenuQuantities(result.Menu.Items); got != 33 {
		t.Fatalf("expected balanced item quantities to sum to 33, got %.2f", got)
	}
}

func TestCalculateEventSupportsUnknownCategoryEqualSplit(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       20,
		TeamMembersCount: 2,
		CategoryPlans: []CategoryPlanInput{
			{
				CategoryName:  "Десерты",
				Strategy:      DistributionEqualSplit,
				TotalQuantity: 10,
				Rounding:      RoundingBalanced,
			},
		},
		MenuItems: []MenuItemInput{
			{Name: "брауни", CategoryName: "Десерты", UnitPrice: 100},
			{Name: "чизкейк", CategoryName: "Десерты", UnitPrice: 150},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if got := sumMenuQuantities(result.Menu.Items); got != 10 {
		t.Fatalf("expected desserts quantity to sum to 10, got %.2f", got)
	}

	for _, item := range result.Menu.Items {
		if item.Quantity != 5 {
			t.Fatalf("expected equal split quantity 5 for %s, got %.2f", item.Name, item.Quantity)
		}
	}
}

func TestCalculateEventRequiresPlanForUnknownCategoryWithoutManualQuantities(t *testing.T) {
	_, err := CalculateEvent(CalculationInput{
		Population:       20,
		TeamMembersCount: 2,
		MenuItems: []MenuItemInput{
			{Name: "брауни", CategoryName: "Десерты", UnitPrice: 100},
		},
	})
	if !errors.Is(err, ErrCategoryPlanRequired) {
		t.Fatalf("expected ErrCategoryPlanRequired, got %v", err)
	}
}

func TestCalculateEventSupportsRecipeIngredientPackages(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       20,
		TeamMembersCount: 2,
		MenuItems: []MenuItemInput{
			{
				Name:           "хот-дог",
				CategoryName:   "Хот-доги",
				ItemType:       "recipe",
				ManualQuantity: floatPtr(10),
				Ingredients: []RecipeIngredientInput{
					{
						Name:            "сосиска",
						Unit:            "шт",
						QuantityPerItem: 1,
						PackageQuantity: 6,
						PackagePrice:    230,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if len(result.Menu.Ingredients) != 1 {
		t.Fatalf("expected 1 ingredient result, got %d", len(result.Menu.Ingredients))
	}

	ingredient := result.Menu.Ingredients[0]
	if ingredient.PackagesNeeded != 2 {
		t.Fatalf("expected 2 packages, got %.2f", ingredient.PackagesNeeded)
	}
	if ingredient.TotalPrice != 460 {
		t.Fatalf("expected ingredient total 460, got %.2f", ingredient.TotalPrice)
	}
}

func TestCalculateEventBreakEvenUsesPopulationAndDeposit(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       10,
		TeamMembersCount: 20,
		Venue: VenueInput{
			PricePerHour: 1000,
			RentHours:    2,
			Deposit:      3000,
		},
		AdditionalCosts: []AdditionalCostInput{
			{Name: "охрана", Amount: 5000},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if result.PaidGuests != 10 {
		t.Fatalf("expected paid guests to equal population 10, got %d", result.PaidGuests)
	}
	if result.Costs.TotalWithoutDeposit != 7000 {
		t.Fatalf("expected total without deposit 7000, got %.2f", result.Costs.TotalWithoutDeposit)
	}
	if result.Costs.TotalWithDeposit != 10000 {
		t.Fatalf("expected total with deposit 10000, got %.2f", result.Costs.TotalWithDeposit)
	}
	if result.Ticket.BreakEvenTicket != 1000 {
		t.Fatalf("expected break-even ticket 1000, got %.2f", result.Ticket.BreakEvenTicket)
	}
}

func TestCalculateEventTicketRecommendationUsesMinimumGuests(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population: 100,
		Venue: VenueInput{
			PricePerHour: 25000,
			RentHours:    2,
			Deposit:      50000,
		},
		PricingMinGuests: 60,
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if result.Ticket.MinimumGuests != 60 {
		t.Fatalf("expected minimum guests 60, got %d", result.Ticket.MinimumGuests)
	}
	if result.Ticket.CostPerPlannedGuest != 1000 {
		t.Fatalf("expected planned guest cost 1000, got %.2f", result.Ticket.CostPerPlannedGuest)
	}
	if math.Round(result.Ticket.MinimumSafeTicket*100)/100 != 1583.33 {
		t.Fatalf("expected minimum safe ticket 1583.33, got %.2f", result.Ticket.MinimumSafeTicket)
	}
	if result.Ticket.RecommendedTicket != 1680 {
		t.Fatalf("expected recommended ticket 1680, got %.2f", result.Ticket.RecommendedTicket)
	}
	if result.Ticket.ExpectedProfitAtMinimum != 800 {
		t.Fatalf("expected minimum attendance profit 800, got %.2f", result.Ticket.ExpectedProfitAtMinimum)
	}
	if result.Ticket.ProfitAtMinimumWithDepositReturn != 50800 {
		t.Fatalf("expected minimum attendance profit with deposit return 50800, got %.2f", result.Ticket.ProfitAtMinimumWithDepositReturn)
	}
	if result.Ticket.ProfitAtPlannedWithoutDepositReturn != 68000 {
		t.Fatalf("expected planned attendance profit without deposit return 68000, got %.2f", result.Ticket.ProfitAtPlannedWithoutDepositReturn)
	}
	if result.Ticket.ProfitAtPlannedWithDepositReturn != 118000 {
		t.Fatalf("expected planned attendance profit with deposit return 118000, got %.2f", result.Ticket.ProfitAtPlannedWithDepositReturn)
	}
	if result.Ticket.RiskAtMinimumWithoutDepositReturn != 0 {
		t.Fatalf("expected zero minimum risk, got %.2f", result.Ticket.RiskAtMinimumWithoutDepositReturn)
	}
}

func TestCalculateEventDefaultsMinimumGuestsToSixtyPercent(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population: 66,
		MenuItems: []MenuItemInput{
			{Name: "пепперони", CategoryName: "пицца", UnitPrice: 900},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if result.Ticket.MinimumGuests != 40 {
		t.Fatalf("expected default minimum guests 40, got %d", result.Ticket.MinimumGuests)
	}
}

func TestCalculateEventUsesTeamLossLimitAndOptimizesMinimumGuests(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       100,
		TeamMembersCount: 5,
		Venue: VenueInput{
			PricePerHour: 100000,
			RentHours:    2,
			Deposit:      50000,
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if result.Ticket.MaxAllowedLoss != 25000 {
		t.Fatalf("expected team loss limit 25000, got %.2f", result.Ticket.MaxAllowedLoss)
	}
	if result.Ticket.MinimumGuests != 81 {
		t.Fatalf("expected optimized minimum guests 81, got %d", result.Ticket.MinimumGuests)
	}
	if result.Ticket.RecommendedTicket != 2780 {
		t.Fatalf("expected recommended ticket 2780, got %.2f", result.Ticket.RecommendedTicket)
	}
	if result.Ticket.ProfitAtMinimumWithoutDepositReturn != -24820 {
		t.Fatalf("expected minimum profit without deposit return -24820, got %.2f", result.Ticket.ProfitAtMinimumWithoutDepositReturn)
	}
	if result.Ticket.ProfitPerOrganizerAtMinimumWithoutDepositReturn != -4964 {
		t.Fatalf("expected per organizer minimum profit without deposit return -4964, got %.2f", result.Ticket.ProfitPerOrganizerAtMinimumWithoutDepositReturn)
	}
}

func TestCalculateEventUsesManualMinimumGuestsAndShowsRisk(t *testing.T) {
	result, err := CalculateEvent(CalculationInput{
		Population:       100,
		TeamMembersCount: 5,
		PricingMinGuests: 60,
		Venue: VenueInput{
			PricePerHour: 100000,
			RentHours:    2,
			Deposit:      50000,
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if result.Ticket.MinimumGuests != 60 {
		t.Fatalf("expected manual minimum guests 60, got %d", result.Ticket.MinimumGuests)
	}
	if result.Ticket.RecommendedTicket != 3980 {
		t.Fatalf("expected safe recommended ticket 3980, got %.2f", result.Ticket.RecommendedTicket)
	}
	if result.Ticket.ProfitAtMinimumWithoutDepositReturn != -11200 {
		t.Fatalf("expected minimum profit without deposit return -11200, got %.2f", result.Ticket.ProfitAtMinimumWithoutDepositReturn)
	}
	if result.Ticket.RiskAtMinimumWithoutDepositReturn != 11200 {
		t.Fatalf("expected minimum risk without deposit return 11200, got %.2f", result.Ticket.RiskAtMinimumWithoutDepositReturn)
	}
	if result.Ticket.RiskPerOrganizerAtMinimumWithoutDepositReturn != 2240 {
		t.Fatalf("expected per organizer minimum risk 2240, got %.2f", result.Ticket.RiskPerOrganizerAtMinimumWithoutDepositReturn)
	}
	if result.Ticket.RiskOverLimit != 0 {
		t.Fatalf("expected no risk over limit, got %.2f", result.Ticket.RiskOverLimit)
	}
}

func TestCalculateEventUsesCompleteActualMenuCost(t *testing.T) {
	actualA := 80.0
	actualB := 120.0
	result, err := CalculateEvent(CalculationInput{
		Population: 10,
		MenuItems: []MenuItemInput{
			{Name: "сок", CategoryName: "напитки", UnitPrice: 100, ActualUnitPrice: &actualA},
			{Name: "чай", CategoryName: "напитки", UnitPrice: 100, ActualUnitPrice: &actualB},
		},
	})
	if err != nil {
		t.Fatalf("CalculateEvent returned error: %v", err)
	}

	if !result.Costs.HasActualMenu {
		t.Fatal("expected complete actual menu cost")
	}
	if result.Costs.ActualMenu != 800 {
		t.Fatalf("expected actual menu cost 800, got %.2f", result.Costs.ActualMenu)
	}
}

func sumMenuQuantities(items []MenuItemCalculationResult) float64 {
	var sum float64
	for _, item := range items {
		sum += item.Quantity
	}

	return math.Round(sum*1000) / 1000
}

func findMenuItem(t *testing.T, items []MenuItemCalculationResult, name string) MenuItemCalculationResult {
	t.Helper()

	for _, item := range items {
		if item.Name == name {
			return item
		}
	}

	t.Fatalf("menu item %q not found", name)
	return MenuItemCalculationResult{}
}

func floatPtr(value float64) *float64 {
	return &value
}

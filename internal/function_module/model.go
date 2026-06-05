package functionmodule

type DistributionStrategy string

const (
	DistributionLoveCoefficients DistributionStrategy = "love_coefficients"
	DistributionEqualSplit       DistributionStrategy = "equal_split"
	DistributionManual           DistributionStrategy = "manual"
)

type RoundingMode string

const (
	RoundingNone     RoundingMode = "none"
	RoundingRound    RoundingMode = "round"
	RoundingCeil     RoundingMode = "ceil"
	RoundingFloor    RoundingMode = "floor"
	RoundingBalanced RoundingMode = "balanced"
)

type CalculationInput struct {
	Population       int
	TeamMembersCount int
	PricingMinGuests int
	MenuItems        []MenuItemInput
	CategoryPlans    []CategoryPlanInput
	Venue            VenueInput
	AdditionalCosts  []AdditionalCostInput
}

type CategoryPlanInput struct {
	CategoryName  string
	Strategy      DistributionStrategy
	TotalQuantity float64
	Rounding      RoundingMode
}

type MenuItemInput struct {
	ID              int64
	Name            string
	CategoryName    string
	ItemType        string
	Unit            string
	UnitPrice       float64
	ActualUnitPrice *float64
	LoveCoefficient float64
	ManualQuantity  *float64
	Ingredients     []RecipeIngredientInput
}

type RecipeIngredientInput struct {
	ID                 int64
	Name               string
	Unit               string
	QuantityPerItem    float64
	PackageQuantity    float64
	PackagePrice       float64
	ActualPackagePrice *float64
}

type VenueInput struct {
	PricePerHour float64
	RentHours    float64
	Deposit      float64
	Equipment    []EquipmentInput
}

type EquipmentInput struct {
	ID       int64
	Name     string
	Quantity int
	Price    float64
}

type AdditionalCostInput struct {
	Name   string
	Amount float64
}

type CalculationResult struct {
	Population       int
	TeamMembersCount int
	PaidGuests       int
	PricingMinGuests int
	Venue            VenueCalculationResult
	Menu             MenuCalculationResult
	AdditionalCosts  []AdditionalCostResult
	Costs            CostBreakdown
	Ticket           TicketCalculationResult
}

type VenueCalculationResult struct {
	RentCost       float64
	Deposit        float64
	EquipmentCost  float64
	EquipmentItems []EquipmentCalculationResult
}

type EquipmentCalculationResult struct {
	ID         int64
	Name       string
	Quantity   int
	UnitPrice  float64
	TotalPrice float64
}

type MenuCalculationResult struct {
	Categories            []MenuCategoryCalculationResult
	Items                 []MenuItemCalculationResult
	Ingredients           []IngredientCalculationResult
	TotalCost             float64
	ActualTotalCost       float64
	HasCompleteActualCost bool
}

type MenuCategoryCalculationResult struct {
	CategoryName  string
	Strategy      DistributionStrategy
	TotalQuantity float64
	ItemsCount    int
	LoveSum       float64
	TotalCost     float64
}

type MenuItemCalculationResult struct {
	ID               int64
	Name             string
	CategoryName     string
	ItemType         string
	Unit             string
	Quantity         float64
	Share            float64
	LoveCoefficient  float64
	UnitPrice        float64
	TotalPrice       float64
	ActualUnitPrice  float64
	ActualTotalPrice float64
	HasActualCost    bool
	IsRecipe         bool
}

type IngredientCalculationResult struct {
	MenuItemID         int64
	MenuItemName       string
	IngredientID       int64
	IngredientName     string
	Unit               string
	QuantityNeeded     float64
	PackageQuantity    float64
	PackagesNeeded     float64
	PackagePrice       float64
	TotalPrice         float64
	ActualPackagePrice float64
	ActualTotalPrice   float64
	HasActualCost      bool
}

type AdditionalCostResult struct {
	Name   string
	Amount float64
}

type CostBreakdown struct {
	VenueRent                 float64
	Deposit                   float64
	Equipment                 float64
	Menu                      float64
	ActualMenu                float64
	HasActualMenu             bool
	Additional                float64
	TotalWithoutDeposit       float64
	TotalWithDeposit          float64
	CashRequired              float64
	ActualTotalWithoutDeposit float64
	ActualTotalWithDeposit    float64
}

type TicketCalculationResult struct {
	PaidGuests                                      int
	MinimumGuests                                   int
	OrganizersCount                                 int
	BreakEvenTicket                                 float64
	CashRequiredPerGuest                            float64
	WithoutDepositPerGuest                          float64
	CostPerPlannedGuest                             float64
	CostPerMinimumGuest                             float64
	MinimumSafeTicket                               float64
	RecommendedTicket                               float64
	ExpectedRevenueAtMinimum                        float64
	ExpectedProfitAtMinimum                         float64
	ExpectedRevenueAtPlanned                        float64
	ProfitAtMinimumWithDepositReturn                float64
	ProfitAtMinimumWithoutDepositReturn             float64
	ProfitAtPlannedWithDepositReturn                float64
	ProfitAtPlannedWithoutDepositReturn             float64
	ProfitPerOrganizerAtMinimumWithDepositReturn    float64
	ProfitPerOrganizerAtMinimumWithoutDepositReturn float64
	ProfitPerOrganizerAtPlannedWithDepositReturn    float64
	ProfitPerOrganizerAtPlannedWithoutDepositReturn float64
	RiskAtMinimumWithDepositReturn                  float64
	RiskAtMinimumWithoutDepositReturn               float64
	RiskPerOrganizerAtMinimumWithDepositReturn      float64
	RiskPerOrganizerAtMinimumWithoutDepositReturn   float64
	RiskOverLimit                                   float64
	MaxAllowedLoss                                  float64
	MaxAllowedLossPerOrganizer                      float64
	PsychologicalCeiling                            float64
	RequiresPriceAboveCeiling                       bool
	Warning                                         string
}

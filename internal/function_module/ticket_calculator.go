package functionmodule

import "math"

const defaultMaxAllowedLoss = 5000.0

var psychologicalTicketLadder = []float64{
	980, 1180, 1280, 1480, 1680, 1780, 1880, 1980,
	2180, 2280, 2480, 2680, 2780, 2980, 3280, 3480,
	3980, 4480, 4980,
}

func calculateTicket(population int, teamMembersCount int, pricingMinGuests int, totalWithoutDeposit float64, totalWithDeposit float64, cashRequired float64) (TicketCalculationResult, error) {
	paidGuests := population
	if paidGuests <= 0 {
		return TicketCalculationResult{}, ErrPaidGuestsInvalid
	}

	organizersCount := resolveOrganizersCount(teamMembersCount)
	maxAllowedLoss := defaultMaxAllowedLoss * float64(organizersCount)
	costPerPlannedGuest := totalWithDeposit / float64(paidGuests)
	psychologicalCeiling := pricingCeiling(costPerPlannedGuest)
	minimumGuests := OptimizePricingMinimumGuests(population, pricingMinGuests, totalWithDeposit, maxAllowedLoss, psychologicalCeiling)
	costPerMinimumGuest := totalWithDeposit / float64(minimumGuests)
	minimumSafeTicket := calculateMinimumSafeTicket(totalWithDeposit, maxAllowedLoss, minimumGuests)
	recommendedTicket := psychologicalCeil(minimumSafeTicket)
	requiresPriceAboveCeiling := recommendedTicket > psychologicalCeiling
	warning := ""

	if requiresPriceAboveCeiling {
		cappedTicket := psychologicalFloor(psychologicalCeiling)
		if cappedTicket > 0 && cappedTicket*float64(minimumGuests)-totalWithDeposit >= -maxAllowedLoss {
			recommendedTicket = cappedTicket
			requiresPriceAboveCeiling = false
			warning = "Цена ограничена психологическим потолком, но удерживает риск в допустимых пределах."
		} else {
			warning = "Чтобы не уйти в минус больше допустимого, рекомендованная цена выше психологического потолка."
		}
	}

	expectedRevenueAtMinimum := recommendedTicket * float64(minimumGuests)
	expectedRevenueAtPlanned := recommendedTicket * float64(paidGuests)
	profitAtMinimumWithDepositReturn := expectedRevenueAtMinimum - totalWithoutDeposit
	profitAtMinimumWithoutDepositReturn := expectedRevenueAtMinimum - totalWithDeposit
	profitAtPlannedWithDepositReturn := expectedRevenueAtPlanned - totalWithoutDeposit
	profitAtPlannedWithoutDepositReturn := expectedRevenueAtPlanned - totalWithDeposit
	riskAtMinimumWithDepositReturn := lossAmount(profitAtMinimumWithDepositReturn)
	riskAtMinimumWithoutDepositReturn := lossAmount(profitAtMinimumWithoutDepositReturn)

	return TicketCalculationResult{
		PaidGuests:                                      paidGuests,
		MinimumGuests:                                   minimumGuests,
		OrganizersCount:                                 organizersCount,
		BreakEvenTicket:                                 costPerPlannedGuest,
		CashRequiredPerGuest:                            cashRequired / float64(paidGuests),
		WithoutDepositPerGuest:                          totalWithoutDeposit / float64(paidGuests),
		CostPerPlannedGuest:                             costPerPlannedGuest,
		CostPerMinimumGuest:                             costPerMinimumGuest,
		MinimumSafeTicket:                               minimumSafeTicket,
		RecommendedTicket:                               recommendedTicket,
		ExpectedRevenueAtMinimum:                        expectedRevenueAtMinimum,
		ExpectedProfitAtMinimum:                         expectedRevenueAtMinimum - totalWithDeposit,
		ExpectedRevenueAtPlanned:                        expectedRevenueAtPlanned,
		ProfitAtMinimumWithDepositReturn:                profitAtMinimumWithDepositReturn,
		ProfitAtMinimumWithoutDepositReturn:             profitAtMinimumWithoutDepositReturn,
		ProfitAtPlannedWithDepositReturn:                profitAtPlannedWithDepositReturn,
		ProfitAtPlannedWithoutDepositReturn:             profitAtPlannedWithoutDepositReturn,
		ProfitPerOrganizerAtMinimumWithDepositReturn:    profitAtMinimumWithDepositReturn / float64(organizersCount),
		ProfitPerOrganizerAtMinimumWithoutDepositReturn: profitAtMinimumWithoutDepositReturn / float64(organizersCount),
		ProfitPerOrganizerAtPlannedWithDepositReturn:    profitAtPlannedWithDepositReturn / float64(organizersCount),
		ProfitPerOrganizerAtPlannedWithoutDepositReturn: profitAtPlannedWithoutDepositReturn / float64(organizersCount),
		RiskAtMinimumWithDepositReturn:                  riskAtMinimumWithDepositReturn,
		RiskAtMinimumWithoutDepositReturn:               riskAtMinimumWithoutDepositReturn,
		RiskPerOrganizerAtMinimumWithDepositReturn:      riskAtMinimumWithDepositReturn / float64(organizersCount),
		RiskPerOrganizerAtMinimumWithoutDepositReturn:   riskAtMinimumWithoutDepositReturn / float64(organizersCount),
		RiskOverLimit:                                   math.Max(0, riskAtMinimumWithoutDepositReturn-maxAllowedLoss),
		MaxAllowedLoss:                                  maxAllowedLoss,
		MaxAllowedLossPerOrganizer:                      defaultMaxAllowedLoss,
		PsychologicalCeiling:                            psychologicalCeiling,
		RequiresPriceAboveCeiling:                       requiresPriceAboveCeiling,
		Warning:                                         warning,
	}, nil
}

func ResolvePricingMinimumGuests(population int, pricingMinGuests int) int {
	maximumGuests := MaxPricingMinimumGuests(population)
	if pricingMinGuests <= 0 {
		pricingMinGuests = int(math.Ceil(float64(population) * 0.6))
		if pricingMinGuests < 1 {
			return 1
		}
		if pricingMinGuests > maximumGuests {
			return maximumGuests
		}
	}
	if pricingMinGuests < 1 {
		return 1
	}

	return pricingMinGuests
}

func MaxPricingMinimumGuests(population int) int {
	if population <= 0 {
		return 1
	}

	maximumGuests := int(math.Floor(float64(population) * 0.85))
	if maximumGuests < 1 {
		return 1
	}
	if maximumGuests > population {
		return population
	}

	return maximumGuests
}

func OptimizePricingMinimumGuests(population int, pricingMinGuests int, totalWithDeposit float64, maxAllowedLoss float64, psychologicalCeiling float64) int {
	minimumGuests := ResolvePricingMinimumGuests(population, pricingMinGuests)
	if pricingMinGuests > 0 {
		return minimumGuests
	}
	maximumGuests := MaxPricingMinimumGuests(population)
	if minimumGuests >= maximumGuests {
		return minimumGuests
	}

	best := minimumGuests
	for guests := minimumGuests; guests <= maximumGuests; guests++ {
		best = guests
		candidate := psychologicalCeil(calculateMinimumSafeTicket(totalWithDeposit, maxAllowedLoss, guests))
		if candidate <= psychologicalCeiling {
			return guests
		}
	}

	return best
}

func resolveOrganizersCount(teamMembersCount int) int {
	if teamMembersCount < 1 {
		return 1
	}

	return teamMembersCount
}

func calculateMinimumSafeTicket(totalWithDeposit float64, maxAllowedLoss float64, guests int) float64 {
	return math.Max(0, (totalWithDeposit-maxAllowedLoss)/float64(guests))
}

func lossAmount(profit float64) float64 {
	if profit >= 0 {
		return 0
	}

	return -profit
}

func pricingCeiling(costPerPlannedGuest float64) float64 {
	if costPerPlannedGuest < 1500 {
		return 1980
	}

	return 2800
}

func psychologicalCeil(value float64) float64 {
	for _, candidate := range psychologicalTicketLadder {
		if candidate >= value {
			return candidate
		}
	}

	return math.Ceil((value+20)/500)*500 - 20
}

func psychologicalFloor(value float64) float64 {
	out := 0.0
	for _, candidate := range psychologicalTicketLadder {
		if candidate <= value {
			out = candidate
		}
	}
	if out > 0 {
		return out
	}

	return math.Max(0, math.Floor((value+20)/500)*500-20)
}

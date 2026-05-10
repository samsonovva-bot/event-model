package functionmodule

func CalculateEvent(input CalculationInput) (CalculationResult, error) {
	if input.Population <= 0 {
		return CalculationResult{}, ErrPopulationRequired
	}
	if input.TeamMembersCount < 0 {
		return CalculationResult{}, ErrTeamCountInvalid
	}

	venue, err := calculateVenue(input.Venue)
	if err != nil {
		return CalculationResult{}, err
	}

	menu, err := calculateMenu(input)
	if err != nil {
		return CalculationResult{}, err
	}

	additionalCosts := make([]AdditionalCostResult, 0, len(input.AdditionalCosts))
	var additionalTotal float64
	for _, cost := range input.AdditionalCosts {
		if cost.Amount < 0 {
			return CalculationResult{}, ErrPriceInvalid
		}
		additionalTotal += cost.Amount
		additionalCosts = append(additionalCosts, AdditionalCostResult{
			Name:   cost.Name,
			Amount: cost.Amount,
		})
	}

	costs := CostBreakdown{
		VenueRent:     venue.RentCost,
		Deposit:       venue.Deposit,
		Equipment:     venue.EquipmentCost,
		Menu:          menu.TotalCost,
		ActualMenu:    menu.ActualTotalCost,
		HasActualMenu: menu.HasCompleteActualCost,
		Additional:    additionalTotal,
	}
	costs.TotalWithoutDeposit = costs.VenueRent + costs.Equipment + costs.Menu + costs.Additional
	costs.TotalWithDeposit = costs.TotalWithoutDeposit + costs.Deposit
	costs.CashRequired = costs.TotalWithDeposit
	if costs.HasActualMenu {
		costs.ActualTotalWithoutDeposit = costs.VenueRent + costs.Equipment + costs.ActualMenu + costs.Additional
		costs.ActualTotalWithDeposit = costs.ActualTotalWithoutDeposit + costs.Deposit
	}

	ticket, err := calculateTicket(input.Population, input.TeamMembersCount, input.PricingMinGuests, costs.TotalWithoutDeposit, costs.TotalWithDeposit, costs.CashRequired)
	if err != nil {
		return CalculationResult{}, err
	}

	return CalculationResult{
		Population:       input.Population,
		TeamMembersCount: input.TeamMembersCount,
		PaidGuests:       ticket.PaidGuests,
		PricingMinGuests: ticket.MinimumGuests,
		Venue:            venue,
		Menu:             menu,
		AdditionalCosts:  additionalCosts,
		Costs:            costs,
		Ticket:           ticket,
	}, nil
}

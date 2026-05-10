package functionmodule

func calculateVenue(input VenueInput) (VenueCalculationResult, error) {
	if input.PricePerHour < 0 || input.RentHours < 0 || input.Deposit < 0 {
		return VenueCalculationResult{}, ErrPriceInvalid
	}

	result := VenueCalculationResult{
		RentCost:       input.PricePerHour * input.RentHours,
		Deposit:        input.Deposit,
		EquipmentItems: make([]EquipmentCalculationResult, 0, len(input.Equipment)),
	}

	for _, item := range input.Equipment {
		if item.Price < 0 {
			return VenueCalculationResult{}, ErrPriceInvalid
		}

		quantity := item.Quantity
		if quantity <= 0 {
			quantity = 1
		}

		total := float64(quantity) * item.Price
		result.EquipmentCost += total
		result.EquipmentItems = append(result.EquipmentItems, EquipmentCalculationResult{
			ID:         item.ID,
			Name:       item.Name,
			Quantity:   quantity,
			UnitPrice:  item.Price,
			TotalPrice: total,
		})
	}

	return result, nil
}

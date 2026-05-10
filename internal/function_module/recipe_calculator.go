package functionmodule

import "strings"

func calculateRecipeItem(item MenuItemInput, quantity float64) (float64, float64, float64, float64, bool, []IngredientCalculationResult, error) {
	if len(item.Ingredients) == 0 {
		return 0, 0, 0, 0, false, nil, ErrRecipeIngredientsEmpty
	}

	results := make([]IngredientCalculationResult, 0, len(item.Ingredients))
	var total float64
	var actualTotal float64
	hasCompleteActualCost := true

	for _, ingredient := range item.Ingredients {
		if strings.TrimSpace(ingredient.Name) == "" ||
			ingredient.QuantityPerItem <= 0 ||
			ingredient.PackageQuantity <= 0 ||
			ingredient.PackagePrice < 0 {
			return 0, 0, 0, 0, false, nil, ErrIngredientInvalid
		}

		quantityNeeded := quantity * ingredient.QuantityPerItem
		packagesNeeded := applyRounding(quantityNeeded/ingredient.PackageQuantity, RoundingCeil)
		price := packagesNeeded * ingredient.PackagePrice
		total += price
		actualPackagePrice := 0.0
		actualPrice := 0.0
		hasActualCost := false
		if ingredient.ActualPackagePrice != nil && *ingredient.ActualPackagePrice > 0 {
			actualPackagePrice = *ingredient.ActualPackagePrice
			actualPrice = packagesNeeded * actualPackagePrice
			actualTotal += actualPrice
			hasActualCost = true
		} else {
			hasCompleteActualCost = false
		}

		results = append(results, IngredientCalculationResult{
			MenuItemID:         item.ID,
			MenuItemName:       item.Name,
			IngredientID:       ingredient.ID,
			IngredientName:     ingredient.Name,
			Unit:               ingredient.Unit,
			QuantityNeeded:     quantityNeeded,
			PackageQuantity:    ingredient.PackageQuantity,
			PackagesNeeded:     packagesNeeded,
			PackagePrice:       ingredient.PackagePrice,
			TotalPrice:         price,
			ActualPackagePrice: actualPackagePrice,
			ActualTotalPrice:   actualPrice,
			HasActualCost:      hasActualCost,
		})
	}

	var unitPrice float64
	if quantity > 0 {
		unitPrice = total / quantity
	}
	var actualUnitPrice float64
	if quantity > 0 && hasCompleteActualCost {
		actualUnitPrice = actualTotal / quantity
	}

	return unitPrice, total, actualUnitPrice, actualTotal, hasCompleteActualCost, results, nil
}

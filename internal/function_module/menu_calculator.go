package functionmodule

import (
	"strings"
)

type menuCategoryGroup struct {
	name  string
	items []MenuItemInput
}

func calculateMenu(input CalculationInput) (MenuCalculationResult, error) {
	plans := categoryPlanMap(input.CategoryPlans)
	groups := groupMenuItems(input.MenuItems)

	result := MenuCalculationResult{
		Categories:            make([]MenuCategoryCalculationResult, 0, len(groups)),
		Items:                 make([]MenuItemCalculationResult, 0, len(input.MenuItems)),
		HasCompleteActualCost: len(input.MenuItems) > 0,
	}

	for _, group := range groups {
		categoryResult, itemResults, ingredientResults, err := calculateMenuCategory(input.Population, group, plans)
		if err != nil {
			return MenuCalculationResult{}, err
		}

		result.Categories = append(result.Categories, categoryResult)
		result.Items = append(result.Items, itemResults...)
		result.Ingredients = append(result.Ingredients, ingredientResults...)
		result.TotalCost += categoryResult.TotalCost
		for _, item := range itemResults {
			if item.HasActualCost {
				result.ActualTotalCost += item.ActualTotalPrice
			} else {
				result.HasCompleteActualCost = false
			}
		}
	}

	return result, nil
}

func categoryPlanMap(plans []CategoryPlanInput) map[string]CategoryPlanInput {
	result := make(map[string]CategoryPlanInput, len(plans))
	for _, plan := range plans {
		name := normalizeCategoryName(plan.CategoryName)
		if name == "" {
			continue
		}
		result[name] = plan
	}

	return result
}

func groupMenuItems(items []MenuItemInput) []menuCategoryGroup {
	byCategory := make(map[string]int)
	groups := make([]menuCategoryGroup, 0)

	for _, item := range items {
		categoryName := categoryDisplayName(item.CategoryName)
		key := normalizeCategoryName(categoryName)
		if key == "" {
			key = normalizeCategoryName(item.CategoryName)
		}

		index, ok := byCategory[key]
		if !ok {
			byCategory[key] = len(groups)
			groups = append(groups, menuCategoryGroup{name: categoryName})
			index = len(groups) - 1
		}

		groups[index].items = append(groups[index].items, item)
	}

	return groups
}

func calculateMenuCategory(population int, group menuCategoryGroup, plans map[string]CategoryPlanInput) (
	MenuCategoryCalculationResult,
	[]MenuItemCalculationResult,
	[]IngredientCalculationResult,
	error,
) {
	if len(group.items) == 0 {
		return MenuCategoryCalculationResult{}, nil, nil, nil
	}

	for _, item := range group.items {
		if strings.TrimSpace(item.Name) == "" {
			return MenuCategoryCalculationResult{}, nil, nil, ErrMenuItemNameRequired
		}
		if strings.TrimSpace(item.CategoryName) == "" {
			return MenuCategoryCalculationResult{}, nil, nil, ErrMenuCategoryRequired
		}
		if item.UnitPrice < 0 {
			return MenuCategoryCalculationResult{}, nil, nil, ErrPriceInvalid
		}
	}

	strategy, totalQuantity, rounding, err := resolveCategoryCalculation(population, group, plans)
	if err != nil {
		return MenuCategoryCalculationResult{}, nil, nil, err
	}

	quantities, shares, loveCoefficients, loveSum, err := distributeCategoryQuantity(group.items, strategy, totalQuantity, rounding)
	if err != nil {
		return MenuCategoryCalculationResult{}, nil, nil, err
	}

	itemResults := make([]MenuItemCalculationResult, 0, len(group.items))
	ingredientResults := make([]IngredientCalculationResult, 0)
	var categoryCost float64

	for i, item := range group.items {
		quantity := quantities[i]
		unitPrice := item.UnitPrice
		totalPrice := quantity * unitPrice
		isRecipe := len(item.Ingredients) > 0 || item.ItemType == "recipe"
		actualUnitPrice := 0.0
		actualTotalPrice := 0.0
		hasActualCost := false

		if isRecipe {
			recipeUnitPrice, recipeTotalPrice, recipeActualUnitPrice, recipeActualTotalPrice, recipeHasActualCost, ingredients, err := calculateRecipeItem(item, quantity)
			if err != nil {
				return MenuCategoryCalculationResult{}, nil, nil, err
			}

			unitPrice = recipeUnitPrice
			totalPrice = recipeTotalPrice
			actualUnitPrice = recipeActualUnitPrice
			actualTotalPrice = recipeActualTotalPrice
			hasActualCost = recipeHasActualCost
			ingredientResults = append(ingredientResults, ingredients...)
		} else if item.ActualUnitPrice != nil && *item.ActualUnitPrice > 0 {
			actualUnitPrice = *item.ActualUnitPrice
			actualTotalPrice = quantity * actualUnitPrice
			hasActualCost = true
		}

		categoryCost += totalPrice
		itemResults = append(itemResults, MenuItemCalculationResult{
			ID:               item.ID,
			Name:             item.Name,
			CategoryName:     group.name,
			ItemType:         item.ItemType,
			Unit:             item.Unit,
			Quantity:         quantity,
			Share:            shares[i],
			LoveCoefficient:  loveCoefficients[i],
			UnitPrice:        unitPrice,
			TotalPrice:       totalPrice,
			ActualUnitPrice:  actualUnitPrice,
			ActualTotalPrice: actualTotalPrice,
			HasActualCost:    hasActualCost,
			IsRecipe:         isRecipe,
		})
	}

	categoryResult := MenuCategoryCalculationResult{
		CategoryName:  group.name,
		Strategy:      strategy,
		TotalQuantity: totalQuantity,
		ItemsCount:    len(group.items),
		LoveSum:       loveSum,
		TotalCost:     categoryCost,
	}

	return categoryResult, itemResults, ingredientResults, nil
}

func resolveCategoryCalculation(population int, group menuCategoryGroup, plans map[string]CategoryPlanInput) (DistributionStrategy, float64, RoundingMode, error) {
	key := normalizeCategoryName(group.name)
	plan, hasPlan := plans[key]

	if rule, ok := categoryRuleByName(group.name); ok {
		strategy := rule.Strategy
		rounding := rule.Rounding
		if hasPlan {
			if plan.Strategy != "" {
				strategy = plan.Strategy
			}
			if plan.Rounding != "" {
				rounding = plan.Rounding
			}
		}

		totalQuantity := float64(population) * rule.ConsumptionPerGuest / rule.UnitDivisor
		if hasPlan && plan.TotalQuantity > 0 {
			totalQuantity = plan.TotalQuantity
		}

		return strategy, totalQuantity, rounding, nil
	}

	if !hasPlan {
		if allItemsHaveManualQuantity(group.items) {
			return DistributionManual, sumManualQuantities(group.items), RoundingNone, nil
		}

		return "", 0, "", ErrCategoryPlanRequired
	}

	strategy := plan.Strategy
	if strategy == "" {
		strategy = DistributionManual
	}

	rounding := plan.Rounding
	if rounding == "" {
		rounding = RoundingNone
	}

	if strategy == DistributionManual {
		if !allItemsHaveManualQuantity(group.items) {
			return "", 0, "", ErrManualQuantityRequired
		}

		return strategy, sumManualQuantities(group.items), rounding, nil
	}

	if plan.TotalQuantity <= 0 {
		return "", 0, "", ErrCategoryQuantityNeeded
	}

	return strategy, plan.TotalQuantity, rounding, nil
}

func distributeCategoryQuantity(items []MenuItemInput, strategy DistributionStrategy, totalQuantity float64, rounding RoundingMode) ([]float64, []float64, []float64, float64, error) {
	quantities := make([]float64, len(items))
	shares := make([]float64, len(items))
	loveCoefficients := make([]float64, len(items))

	switch strategy {
	case DistributionManual:
		for i, item := range items {
			if item.ManualQuantity == nil {
				return nil, nil, nil, 0, ErrManualQuantityRequired
			}
			quantity := *item.ManualQuantity
			if quantity < 0 {
				return nil, nil, nil, 0, ErrManualQuantityRequired
			}
			quantities[i] = applyRounding(quantity, rounding)
			if totalQuantity > 0 {
				shares[i] = quantity / totalQuantity
			}
		}

		return quantities, shares, loveCoefficients, 0, nil

	case DistributionEqualSplit:
		if totalQuantity <= 0 {
			return nil, nil, nil, 0, ErrCategoryQuantityNeeded
		}

		raw := make([]float64, len(items))
		for i := range items {
			shares[i] = 1 / float64(len(items))
			raw[i] = totalQuantity * shares[i]
		}

		quantities = applyQuantityRounding(raw, totalQuantity, rounding)
		return quantities, shares, loveCoefficients, 0, nil

	case DistributionLoveCoefficients:
		if totalQuantity <= 0 {
			return nil, nil, nil, 0, ErrCategoryQuantityNeeded
		}

		loveCoefficients, loveSum := normalizeLoveCoefficients(items)
		raw := make([]float64, len(items))
		for i, love := range loveCoefficients {
			shares[i] = love / loveSum
			raw[i] = totalQuantity * shares[i]
		}

		quantities = applyQuantityRounding(raw, totalQuantity, rounding)
		return quantities, shares, loveCoefficients, loveSum, nil

	default:
		return nil, nil, nil, 0, ErrCategoryPlanRequired
	}
}

func applyQuantityRounding(values []float64, targetTotal float64, rounding RoundingMode) []float64 {
	if rounding == RoundingBalanced {
		return balancedRound(values, targetTotal)
	}

	result := make([]float64, len(values))
	for i, value := range values {
		result[i] = applyRounding(value, rounding)
	}

	return result
}

func normalizeLoveCoefficients(items []MenuItemInput) ([]float64, float64) {
	values := make([]float64, len(items))
	var positiveSum float64
	var positiveCount int

	for i, item := range items {
		if item.LoveCoefficient > 0 {
			values[i] = item.LoveCoefficient
			positiveSum += item.LoveCoefficient
			positiveCount++
		}
	}

	defaultValue := 1.0
	if positiveCount > 0 {
		defaultValue = positiveSum / float64(positiveCount)
	}

	var sum float64
	for i := range values {
		if values[i] <= 0 {
			values[i] = defaultValue
		}
		sum += values[i]
	}

	return values, sum
}

func allItemsHaveManualQuantity(items []MenuItemInput) bool {
	for _, item := range items {
		if item.ManualQuantity == nil {
			return false
		}
	}

	return true
}

func sumManualQuantities(items []MenuItemInput) float64 {
	var sum float64
	for _, item := range items {
		if item.ManualQuantity != nil {
			sum += *item.ManualQuantity
		}
	}

	return sum
}

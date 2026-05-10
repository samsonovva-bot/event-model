package functionmodule

import "strings"

type CategoryRule struct {
	Key                 string
	Name                string
	Aliases             []string
	ConsumptionPerGuest float64
	UnitDivisor         float64
	Unit                string
	Strategy            DistributionStrategy
	Rounding            RoundingMode
}

var knownCategoryRules = []CategoryRule{
	{
		Key:                 "pizza",
		Name:                "Пицца",
		Aliases:             []string{"пицца", "пиццы", "pizza"},
		ConsumptionPerGuest: 4,
		UnitDivisor:         8,
		Unit:                "шт",
		Strategy:            DistributionLoveCoefficients,
		Rounding:            RoundingBalanced,
	},
	{
		Key:                 "juice",
		Name:                "Соки",
		Aliases:             []string{"сок", "соки", "напитки", "juice"},
		ConsumptionPerGuest: 0.8,
		UnitDivisor:         1,
		Unit:                "л",
		Strategy:            DistributionLoveCoefficients,
		Rounding:            RoundingBalanced,
	},
	{
		Key:                 "snacks",
		Name:                "Закуски",
		Aliases:             []string{"закуска", "закуски", "снеки", "snacks"},
		ConsumptionPerGuest: 0.4,
		UnitDivisor:         1,
		Unit:                "пач",
		Strategy:            DistributionLoveCoefficients,
		Rounding:            RoundingBalanced,
	},
}

func KnownCategoryRules() []CategoryRule {
	rules := make([]CategoryRule, len(knownCategoryRules))
	copy(rules, knownCategoryRules)

	return rules
}

func categoryRuleByName(name string) (CategoryRule, bool) {
	normalized := normalizeCategoryName(name)
	for _, rule := range knownCategoryRules {
		if normalizeCategoryName(rule.Name) == normalized || normalizeCategoryName(rule.Key) == normalized {
			return rule, true
		}
		for _, alias := range rule.Aliases {
			if normalizeCategoryName(alias) == normalized {
				return rule, true
			}
		}
	}

	return CategoryRule{}, false
}

func normalizeCategoryName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.ReplaceAll(name, "ё", "е")
	name = strings.Join(strings.Fields(name), " ")

	return name
}

func categoryDisplayName(name string) string {
	if rule, ok := categoryRuleByName(name); ok {
		return rule.Name
	}

	return strings.TrimSpace(name)
}

func DefaultLoveCoefficient(categoryName string, itemName string) float64 {
	return defaultLoveCoefficient(categoryName, itemName)
}

func defaultLoveCoefficient(categoryName string, itemName string) float64 {
	rule, ok := categoryRuleByName(categoryName)
	if !ok {
		return 0
	}

	itemName = normalizeCategoryName(itemName)
	if itemName == "" {
		return 0
	}

	switch rule.Key {
	case "pizza":
		return mapDefaultLoveCoefficient(itemName, map[string]float64{
			"маргарита":        3,
			"ветчина и грибы":  4,
			"пепперони":        7,
			"песто":            2,
			"карбонара":        5,
			"гавайская":        2,
			"мясная":           5,
			"цыпленок барбекю": 3,
			"двойной цыпленок": 4,
		})
	case "juice":
		return mapDefaultLoveCoefficient(itemName, map[string]float64{
			"яблоко":      0.62,
			"ананас":      0.47,
			"вишня":       0.6,
			"апельсин":    0.54,
			"мультифрукт": 0.66,
			"томат":       0.1,
		})
	case "snacks":
		return mapDefaultLoveCoefficient(itemName, map[string]float64{
			"чипсы с луком":    8,
			"чипсы с зеленью":  7,
			"чипсы с паприкой": 5,
			"чипсы с солью":    5,
			"чипсы с крабом":   4,
			"начос":            3,
		})
	default:
		return 0
	}
}

func mapDefaultLoveCoefficient(itemName string, values map[string]float64) float64 {
	if value, ok := values[itemName]; ok {
		return value
	}

	for name, value := range values {
		if strings.Contains(itemName, name) || strings.Contains(name, itemName) {
			return value
		}
	}

	return 0
}

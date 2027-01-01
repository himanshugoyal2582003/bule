package main

import (
	"sort"
	"strings"
)

var colourGroups = map[string]string{
	"navy": "blue", "royal": "blue", "sky": "blue", "cobalt": "blue", "teal": "blue", "cyan": "blue", "blue": "blue",
	"grey": "gray", "gray": "gray", "charcoal": "gray", "silver": "gray", "slate": "gray",
	"black": "black", "matte black": "black", "jet": "black", "dark": "black",
	"white": "white", "cream": "white", "ivory": "white", "beige": "white",
	"red": "red", "crimson": "red", "maroon": "red", "burgundy": "red",
	"green": "green", "olive": "green", "mint": "green", "forest": "green",
	"yellow": "yellow", "gold": "yellow", "amber": "yellow",
	"pink": "pink", "rose": "pink", "magenta": "pink",
	"purple": "purple", "violet": "purple", "lavender": "purple",
	"brown": "brown", "tan": "brown", "leather": "brown",
	"orange": "orange",
}

var itemSynonyms = map[string]string{
	"water bottle": "bottle", "flask": "bottle", "tumbler": "bottle", "thermos": "bottle", "sipper": "bottle",
	"hoodie": "hoodie", "sweatshirt": "hoodie", "pullover": "hoodie", "jacket": "jacket",
	"airpods": "earbuds", "earphones": "earbuds", "headphones": "earbuds", "buds": "earbuds",
	"id card": "id", "student id": "id", "campus card": "id", "badge": "id",
	"charger": "charger", "adapter": "charger", "power bank": "charger", "cable": "charger",
	"backpack": "bag", "rucksack": "bag", "tote": "bag", "pouch": "bag",
	"spectacles": "glasses", "eyeglasses": "glasses", "sunglasses": "glasses",
	"notebook": "notebook", "diary": "notebook", "binder": "notebook",
	"keys": "keys", "keychain": "keys",
	"umbrella": "umbrella",
	"wallet": "wallet", "purse": "wallet",
	"watch": "watch", "smartwatch": "watch",
	"calculator": "calculator",
	"laptop": "laptop", "macbook": "laptop",
}

func normalizeText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer(",", " ", ".", " ", "-", " ", "_", " ", "/", " ", "(", " ", ")", " ")
	return strings.Join(strings.Fields(replacer.Replace(s)), " ")
}

func canonicalColour(c string) string {
	norm := normalizeText(c)
	if g, ok := colourGroups[norm]; ok {
		return g
	}
	for k, g := range colourGroups {
		if strings.Contains(norm, k) {
			return g
		}
	}
	return norm
}

func canonicalItem(item string) string {
	norm := normalizeText(item)
	if s, ok := itemSynonyms[norm]; ok {
		return s
	}
	for k, s := range itemSynonyms {
		if strings.Contains(norm, k) {
			return s
		}
	}
	return norm
}

func tokenize(s string) map[string]bool {
	out := make(map[string]bool)
	for _, w := range strings.Fields(normalizeText(s)) {
		if len(w) > 1 {
			out[w] = true
		}
	}
	return out
}

func scoreMatch(target Report, candidate Report) MatchResult {
	score := 0
	var reasons []string

	tItem := canonicalItem(target.Item)
	cItem := canonicalItem(candidate.Item)
	if tItem != "" && cItem != "" {
		if tItem == cItem {
			score += 45
			reasons = append(reasons, "Item category match")
		} else if strings.Contains(normalizeText(candidate.Item), normalizeText(target.Item)) ||
			strings.Contains(normalizeText(target.Item), normalizeText(candidate.Item)) {
			score += 35
			reasons = append(reasons, "Similar item name")
		}
	}

	tCol := canonicalColour(target.Colour)
	cCol := canonicalColour(candidate.Colour)
	if tCol != "" && cCol != "" {
		if normalizeText(target.Colour) == normalizeText(candidate.Colour) {
			score += 25
			reasons = append(reasons, "Exact colour match")
		} else if tCol == cCol {
			score += 22
			reasons = append(reasons, "Similar colour ("+target.Colour+" ~ "+candidate.Colour+")")
		}
	}

	tPlace := normalizeText(target.Place)
	cPlace := normalizeText(candidate.Place)
	if tPlace != "" && cPlace != "" {
		if tPlace == cPlace {
			score += 18
			reasons = append(reasons, "Same hotspot ("+candidate.Place+")")
		} else if strings.Contains(cPlace, tPlace) || strings.Contains(tPlace, cPlace) {
			score += 12
			reasons = append(reasons, "Nearby place")
		}
	}

	tBrand := normalizeText(target.Brand)
	cBrand := normalizeText(candidate.Brand)
	if tBrand != "" && cBrand != "" && tBrand != "unbranded" && cBrand != "unbranded" {
		if tBrand == cBrand {
			score += 12
			reasons = append(reasons, "Same brand ("+candidate.Brand+")")
		}
	}

	tTokens := tokenize(target.Item + " " + target.Colour + " " + target.Description)
	cTokens := tokenize(candidate.Item + " " + candidate.Colour + " " + candidate.Description)
	overlap := 0
	for k := range tTokens {
		if cTokens[k] {
			overlap++
		}
	}
	if overlap > 0 {
		bonus := overlap * 4
		if bonus > 12 {
			bonus = 12
		}
		score += bonus
	}

	if score > 99 {
		score = 99
	}

	return MatchResult{
		Report:  candidate,
		Score:   score,
		Reasons: reasons,
	}
}

func findMatches(target Report, all []Report) []MatchResult {
	oppositeType := "found"
	if target.Type == "found" {
		oppositeType = "lost"
	}

	var results []MatchResult
	for _, cand := range all {
		if cand.ID == target.ID || cand.Type != oppositeType || cand.Status == "reunited" {
			continue
		}
		m := scoreMatch(target, cand)
		if m.Score >= 30 {
			results = append(results, m)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > 8 {
		results = results[:8]
	}
	return results
}

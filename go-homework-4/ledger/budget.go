package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Budget stores the spending limit for one category.
type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Period   string  `json:"period,omitempty"`
}

// Validate checks whether the budget contains valid data.
func (b Budget) Validate() error {
	if b.Category == "" {
		return errors.New("budget category cannot be empty")
	}
	if b.Limit <= 0 {
		return errors.New("budget limit must be greater than zero")
	}

	return nil
}

// budgets stores budgets by category.
var budgets = make(map[string]Budget)

// SetBudget validates and adds a budget or updates the existing budget.
func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	budgets[b.Category] = b
	return nil
}

// LoadBudgets reads a JSON array of budgets and stores each one via SetBudget.
func LoadBudgets(r io.Reader) error {
	var loadedBudgets []Budget

	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&loadedBudgets); err != nil {
		return fmt.Errorf("decode budgets JSON: %w", err)
	}

	for _, budget := range loadedBudgets {
		if err := SetBudget(budget); err != nil {
			return fmt.Errorf("load budget for category %q: %w", budget.Category, err)
		}
	}

	return nil
}

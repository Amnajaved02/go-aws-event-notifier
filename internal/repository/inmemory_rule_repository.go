package repository

import (
	"sync"
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
)

type InMemoryRuleRepository struct{
	rules map[string]models.Rule
	mu sync.RWMutex
}

func NewInMemoryRuleRepository() *InMemoryRuleRepository{
	return &InMemoryRuleRepository{
		rules: make(map[string]models.Rule),
	}
}

func (r *InMemoryRuleRepository) Create(rule models.Rule) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rules[rule.ID] = rule
	return nil
}

func (r *InMemoryRuleRepository) GetAll() ([]models.Rule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rules := make([]models.Rule, 0, len(r.rules))
	for _, rule := range r.rules{
		rules = append(rules, rule)
	}

	return rules, nil
}

func (r *InMemoryRuleRepository) GetByMetric(metric string) ([]models.Rule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []models.Rule
	for _, rule := range r.rules {
		if rule.Metric == metric {
			result = append(result, rule)
		}
	}

	return result, nil
}
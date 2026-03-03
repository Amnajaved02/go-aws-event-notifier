package repository

import (
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
)

type RuleRepository interface{
	Create(rule models.Rule) error
	GetAll() ([]models.Rule, error)
	GetByMetric(metric string) ([]models.Rule, error)
}


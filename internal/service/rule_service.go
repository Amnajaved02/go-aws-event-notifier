package service

import (
	"context"
	"fmt"

	// "github.com/Amnajaved02/go-aws-notifier/internal/evaluator"
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
	"github.com/Amnajaved02/go-aws-notifier/internal/notifier"
	"github.com/Amnajaved02/go-aws-notifier/internal/repository"
)

type RuleService struct {
	repo repository.RuleRepository
}

func NewRuleService(repo repository.RuleRepository) *RuleService {
	return &RuleService{
		repo: repo,
	}
}

func (s *RuleService) CreateRule(rule models.Rule) error {
	return s.repo.Create(rule)
}

func (s *RuleService) ProcessEvent(ctx context.Context, event models.Event, n *notifier.SNSNotifier) ([]models.Rule, error) {
	// rules, err := s.repo.GetByMetric(event.Metric)
	// if err != nil {
	// 	return nil, err
	// }

	var triggered []models.Rule

	// for _, rule := range rules {
		// if evaluator.Evaluate(rule, event) {
		// 	msg := fmt.Sprintf("🚨 Alert generated for metric: %s. Threshold: %v, Value observed: %v", event.Metric, rule.Threshold, event.Value)
		// 	n.Send(ctx, msg)
		// 	triggered = append(triggered, rule)
		// }
		if event.Metric == "cpu_usage" && event.Value > 80 {
			msg := fmt.Sprintf("🚨 CPU usage high: %.2f", event.Value)
			fmt.Printf("Notification: %s", msg)

			err := n.Send(ctx, msg)
			if err != nil {
    			fmt.Println("SNS ERROR:", err)
			} else {
    			fmt.Println("SNS PUBLISH SUCCESS")
			}
		}
	// }

	return triggered, nil
}

func (s *RuleService) GetAllRules() []models.Rule {
	rules, err := s.repo.GetAll()
	if err != nil {
		return nil
	}

	return rules
}

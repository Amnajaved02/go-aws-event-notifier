package evaluator

import (
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
)

func Evaluate(rule models.Rule, event models.Event) bool {
	// if the metrics dont match no need to compare values
	if event.Metric != rule.Metric{
		return false
	}

	switch rule.Operator{
	case ">":
		return event.Value > rule.Threshold
	case "<":	
		return event.Value < rule.Threshold
	case "=":
		return event.Value == rule.Threshold	
	default:
		return false	
	}
}
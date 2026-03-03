package handler

import (
	"net/http"

	"github.com/Amnajaved02/go-aws-notifier/internal/dto"
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
	"github.com/Amnajaved02/go-aws-notifier/internal/service"
	"github.com/gin-gonic/gin"
)

type RuleHandler struct {
    ruleService *service.RuleService
}

func NewRuleHandler(s *service.RuleService) *RuleHandler {
    return &RuleHandler{ruleService: s}
}

func (h *RuleHandler) CreateRule(c *gin.Context) {
    var req dto.CreateRuleRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    rule := models.Rule{
        ID:        req.ID,
        Metric:    req.Metric,
        Operator:  req.Operator,
        Threshold: req.Threshold,
    }

    if err := h.ruleService.CreateRule(rule); err != nil {
        c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
        return
    }

    response := dto.RuleResponse{
        ID:        rule.ID,
        Metric:    rule.Metric,
        Operator:  rule.Operator,
        Threshold: rule.Threshold,
    }

    c.JSON(http.StatusCreated, response)
}

func (h *RuleHandler) GetRules(c *gin.Context) {
    rules := h.ruleService.GetAllRules()

    var response []dto.RuleResponse
    for _, r := range rules {
        response = append(response, dto.RuleResponse{
            ID:        r.ID,
            Metric:    r.Metric,
            Operator:  r.Operator,
            Threshold: r.Threshold,
        })
    }

    c.JSON(http.StatusOK, response)
}
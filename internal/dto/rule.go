package dto

type CreateRuleRequest struct{
	ID        string  `json:"id" binding:"required"`
    Metric    string  `json:"metric" binding:"required"`
    Operator  string  `json:"operator" binding:"required"`
    Threshold float64 `json:"threshold" binding:"required"`
}

type RuleResponse struct{
	ID        string  `json:"id"`
    Metric    string  `json:"metric"`
    Operator  string  `json:"operator"`
    Threshold float64 `json:"threshold"`
}
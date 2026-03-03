package dto

type EventRequest struct{
	Metric string `json:"metric"`
	Value  float64 `json:"value"`
}

type EventResponse struct{
    TriggeredRules []string `json:"triggered_rules"`
}
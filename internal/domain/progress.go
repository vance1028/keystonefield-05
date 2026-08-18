package domain

type PlanProgress struct {
	PlanID    string `json:"plan_id"`
	Sites     int    `json:"sites"`
	Required  int    `json:"required"`
	Collected int    `json:"collected"`
	Received  int    `json:"received"`
	Testing   int    `json:"testing"`
	Approved  int    `json:"approved"`
	Rejected  int    `json:"rejected"`
	Disposed  int    `json:"disposed"`
}

func (p PlanProgress) Complete() bool {
	return p.Required > 0 && p.Collected >= p.Required && p.Rejected == 0
}

func (p PlanProgress) Remaining() int {
	if p.Required <= p.Collected {
		return 0
	}
	return p.Required - p.Collected
}

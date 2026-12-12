package entity

type ProvisionInput struct {
	UserID     int64
	InstanceID string
	ServiceID  string
	PlanID     string
	Parameters map[string]any
}

type UpdateInput ProvisionInput

type DeprovisionInput struct {
	UserID     int64
	InstanceID string
}

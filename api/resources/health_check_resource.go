package resources

type HealthResource struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

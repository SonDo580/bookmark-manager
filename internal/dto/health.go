package dto

type HealthCheckResponse struct {
	MessageResponse
	ServiceName string `json:"service_name"`
	InstanceID  string `json:"instance_id"`
}

package jobs

import (
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
)

const QueueDefault = "default"

type TenantPayload struct {
	TenantID string `json:"tenant_id"`
	JobID    string `json:"job_id"`
}

func (p TenantPayload) Marshal() ([]byte, error) {
	if p.TenantID == "" || p.JobID == "" {
		return nil, fmt.Errorf("tenant_id and job_id are required")
	}
	return json.Marshal(p)
}
func ParseTenantPayload(b []byte) (TenantPayload, error) {
	var p TenantPayload
	err := json.Unmarshal(b, &p)
	if err != nil {
		return p, err
	}
	if p.TenantID == "" || p.JobID == "" {
		return p, fmt.Errorf("tenant_id and job_id are required")
	}
	return p, nil
}
func NewClient(redisAddr, redisPassword string) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr, Password: redisPassword})
}
func NewServer(redisAddr, redisPassword string) *asynq.Server {
	return asynq.NewServer(asynq.RedisClientOpt{Addr: redisAddr, Password: redisPassword}, asynq.Config{Queues: map[string]int{QueueDefault: 5}})
}
func NewTenantTask(taskType string, p TenantPayload) (*asynq.Task, error) {
	b, err := p.Marshal()
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(taskType, b), nil
}
func NewMux() *asynq.ServeMux { return asynq.NewServeMux() }

package api

type CreateTaskRequest struct {
	Type              string `json:"type"`
	URL               string `json:"url"`
	Body              any    `json:"body"`
	Secret            string `json:"secret"`
	ExecutionTimeUnix int64  `json:"execute_at"`
}

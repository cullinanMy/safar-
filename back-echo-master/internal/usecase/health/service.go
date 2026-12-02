package health

type Status struct {
	Status string `json:"status"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Readiness() Status {
	return Status{Status: "ready"}
}

func (s *Service) Liveness() Status {
	return Status{Status: "ok"}
}

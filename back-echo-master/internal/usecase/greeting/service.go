package greeting

import "fmt"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Greet(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}

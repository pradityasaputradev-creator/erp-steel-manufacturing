package inventory

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) List() ([]Material, error) { return s.repo.FindAll() }

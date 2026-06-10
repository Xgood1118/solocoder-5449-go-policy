package policy

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"policycli/internal/models"
	"policycli/internal/premium"
	"policycli/internal/storage"
)

type Service struct {
	store *storage.Store
}

func NewService(store *storage.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(p *models.Policy) error {
	if p.PolicyNo == "" {
		prefix := getPolicyPrefix(p.Type)
		no, err := s.store.GetNextPolicyNo(prefix)
		if err != nil {
			return fmt.Errorf("generate policy no: %w", err)
		}
		p.PolicyNo = no
	}
	if p.ID == "" {
		p.ID = fmt.Sprintf("pol_%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = models.StatusActive
	}
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	if p.EffectiveDate.IsZero() {
		p.EffectiveDate = now
	}

	result, err := premium.CalculatePremium(p)
	if err != nil {
		return fmt.Errorf("calculate premium: %w", err)
	}
	p.Premium = result.FinalPremium
	p.Tax = result.Tax
	p.TotalPremium = result.Total
	p.NCDFactor = result.NCDFactor

	return s.store.SavePolicy(p)
}

func (s *Service) Get(policyNo string) (*models.Policy, error) {
	return s.store.GetPolicy(policyNo)
}

func (s *Service) List(policyType, status, agent, keyword string) ([]*models.Policy, error) {
	filter := func(p *models.Policy) bool {
		if policyType != "" && string(p.Type) != policyType {
			return false
		}
		if status != "" && string(p.Status) != status {
			return false
		}
		if agent != "" && !strings.Contains(strings.ToLower(p.Agent), strings.ToLower(agent)) {
			return false
		}
		if keyword != "" {
			kw := strings.ToLower(keyword)
			if !strings.Contains(strings.ToLower(p.PolicyNo), kw) &&
				!strings.Contains(strings.ToLower(p.Policyholder), kw) &&
				!strings.Contains(strings.ToLower(p.PolicyholderID), kw) {
				return false
			}
		}
		return true
	}
	return s.store.ListPolicies(filter)
}

func (s *Service) Update(p *models.Policy) error {
	existing, err := s.store.GetPolicy(p.PolicyNo)
	if err != nil {
		return err
	}
	if existing.Status == models.StatusLost {
		return errors.New("保单已挂失，请先解挂")
	}
	p.UpdatedAt = time.Now()
	p.CreatedAt = existing.CreatedAt

	result, err := premium.CalculatePremium(p)
	if err != nil {
		return fmt.Errorf("calculate premium: %w", err)
	}
	p.Premium = result.FinalPremium
	p.Tax = result.Tax
	p.TotalPremium = result.Total

	return s.store.SavePolicy(p)
}

func (s *Service) Delete(policyNo string) error {
	return s.store.DeletePolicy(policyNo)
}

func (s *Service) ChangeStatus(policyNo string, newStatus models.PolicyStatus) error {
	p, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return err
	}
	if !isValidStatusTransition(p.Status, newStatus) {
		return fmt.Errorf("invalid status transition: %s -> %s", p.Status, newStatus)
	}
	p.Status = newStatus
	p.UpdatedAt = time.Now()
	return s.store.SavePolicy(p)
}

func (s *Service) ReportLost(policyNo string) error {
	p, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return err
	}
	if p.Status == models.StatusLost {
		return errors.New("保单已处于挂失状态")
	}
	p.Status = models.StatusLost
	p.UpdatedAt = time.Now()
	return s.store.SavePolicy(p)
}

func (s *Service) UnreportLost(policyNo string) error {
	p, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return err
	}
	if p.Status != models.StatusLost {
		return errors.New("保单未处于挂失状态")
	}
	p.Status = models.StatusActive
	p.UpdatedAt = time.Now()
	return s.store.SavePolicy(p)
}

func (s *Service) Surrender(policyNo string, surrenderDate time.Time) (*models.SurrenderResult, error) {
	p, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return nil, err
	}
	if p.Status == models.StatusLost {
		return nil, errors.New("保单已挂失，请先解挂")
	}
	if p.Status != models.StatusActive && p.Status != models.StatusEndorsed {
		return nil, fmt.Errorf("保单状态 %s 不能退保", p.Status)
	}

	result, err := premium.CalculateSurrender(p, surrenderDate)
	if err != nil {
		return nil, err
	}

	p.Status = models.StatusSurrender
	p.UpdatedAt = time.Now()
	if err := s.store.SavePolicy(p); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) CheckLost(policyNo string) error {
	p, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return err
	}
	if p.Status == models.StatusLost {
		return errors.New("保单已挂失，请先解挂")
	}
	return nil
}

func getPolicyPrefix(t models.PolicyType) string {
	switch t {
	case models.PolicyTypeAuto:
		return "AU"
	case models.PolicyTypeProperty:
		return "PR"
	case models.PolicyTypeLife:
		return "LI"
	case models.PolicyTypeLiability:
		return "LB"
	case models.PolicyTypeCredit:
		return "CR"
	case models.PolicyTypeGuarantee:
		return "GU"
	default:
		return "PL"
	}
}

func isValidStatusTransition(from, to models.PolicyStatus) bool {
	validTransitions := map[models.PolicyStatus][]models.PolicyStatus{
		models.StatusActive: {
			models.StatusExpired,
			models.StatusSurrender,
			models.StatusClaimed,
			models.StatusEndorsed,
			models.StatusLost,
			models.StatusPendingUW,
		},
		models.StatusEndorsed: {
			models.StatusExpired,
			models.StatusSurrender,
			models.StatusClaimed,
			models.StatusEndorsed,
			models.StatusLost,
			models.StatusActive,
		},
		models.StatusPendingUW: {
			models.StatusActive,
			models.StatusEndorsed,
			models.StatusLost,
		},
		models.StatusLost: {
			models.StatusActive,
		},
	}
	validTos, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, vt := range validTos {
		if vt == to {
			return true
		}
	}
	return false
}

func (s *Service) AgentReport(agent string) (map[string]interface{}, error) {
	policies, err := s.List("", "", agent, "")
	if err != nil {
		return nil, err
	}

	totalPremium := 0.0
	countByType := make(map[string]int)
	countByStatus := make(map[string]int)

	for _, p := range policies {
		totalPremium += p.TotalPremium
		countByType[string(p.Type)]++
		countByStatus[string(p.Status)]++
	}

	return map[string]interface{}{
		"agent":          agent,
		"total_policies": len(policies),
		"total_premium":  totalPremium,
		"by_type":        countByType,
		"by_status":      countByStatus,
	}, nil
}

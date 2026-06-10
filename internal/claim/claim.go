package claim

import (
	"fmt"
	"time"

	"policycli/internal/endorse"
	"policycli/internal/models"
	"policycli/internal/storage"
)

type Service struct {
	store          *storage.Store
	endorseService *endorse.Service
}

func NewService(store *storage.Store, endorseService *endorse.Service) *Service {
	return &Service{store: store, endorseService: endorseService}
}

func (s *Service) Create(c *models.Claim) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("clm_%d", time.Now().UnixNano())
	}
	if c.ClaimNo == "" {
		prefix := "CL"
		seq := s.getNextClaimSeq()
		c.ClaimNo = fmt.Sprintf("%s%08d", prefix, seq)
	}
	if c.Status == "" {
		c.Status = "reported"
	}
	if c.ReportedDate.IsZero() {
		c.ReportedDate = time.Now()
	}

	if _, err := s.store.GetPolicy(c.PolicyNo); err != nil {
		return fmt.Errorf("关联保单不存在: %w", err)
	}

	if err := s.store.SaveClaim(c); err != nil {
		return err
	}

	if c.Status == "paid" || c.Status == "settled" {
		_ = s.endorseService.RecalcNCDOnClaim(c.PolicyNo, "理赔结案: "+c.ClaimNo)
	}

	return nil
}

func (s *Service) Get(id string) (*models.Claim, error) {
	return s.store.GetClaim(id)
}

func (s *Service) ListByPolicy(policyNo string) ([]*models.Claim, error) {
	return s.store.ListClaimsByPolicy(policyNo)
}

func (s *Service) List(status, policyNo string) ([]*models.Claim, error) {
	filter := func(c *models.Claim) bool {
		if status != "" && c.Status != status {
			return false
		}
		if policyNo != "" && c.PolicyNo != policyNo {
			return false
		}
		return true
	}
	return s.store.ListClaims(filter)
}

func (s *Service) UpdateStatus(claimID, newStatus string) error {
	c, err := s.store.GetClaim(claimID)
	if err != nil {
		return err
	}
	c.Status = newStatus
	if err := s.store.SaveClaim(c); err != nil {
		return err
	}

	if newStatus == "paid" || newStatus == "settled" {
		_ = s.endorseService.RecalcNCDOnClaim(c.PolicyNo, "理赔状态变更: "+newStatus)
	}

	return nil
}

func (s *Service) getNextClaimSeq() int {
	claims, _ := s.store.ListClaims(nil)
	return len(claims) + 1
}

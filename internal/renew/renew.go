package renew

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"policycli/internal/config"
	"policycli/internal/models"
	"policycli/internal/policy"
	"policycli/internal/storage"
)

type Service struct {
	store         *storage.Store
	policyService *policy.Service
}

func NewService(store *storage.Store, policyService *policy.Service) *Service {
	return &Service{store: store, policyService: policyService}
}

func (s *Service) CheckAndGenerateReminders() ([]*models.RenewalReminder, error) {
	policies, err := s.store.ListPolicies(func(p *models.Policy) bool {
		return p.Status == models.StatusActive || p.Status == models.StatusEndorsed
	})
	if err != nil {
		return nil, err
	}

	today := time.Now()
	daysThresholds := []int{60, 30, 7}
	var newReminders []*models.RenewalReminder

	for _, p := range policies {
		daysLeft := int(p.EndDate.Sub(today).Hours() / 24)

		for _, threshold := range daysThresholds {
			if daysLeft == threshold || (daysLeft < threshold && daysLeft > threshold-5) {
				existing, _ := s.store.ListReminders(func(r *models.RenewalReminder) bool {
					return r.PolicyNo == p.PolicyNo && r.DaysLeft == threshold && !r.Notified
				})
				if len(existing) == 0 {
					reminder := &models.RenewalReminder{
						ID:           fmt.Sprintf("rem_%d_%d", time.Now().UnixNano(), threshold),
						PolicyNo:     p.PolicyNo,
						ReminderDate: today,
						DaysLeft:     threshold,
						Notified:     false,
					}
					if err := s.store.SaveReminder(reminder); err != nil {
						return nil, err
					}
					newReminders = append(newReminders, reminder)
				}
			}
		}
	}

	return newReminders, nil
}

func (s *Service) SendReminders() ([]string, error) {
	reminders, err := s.store.ListReminders(func(r *models.RenewalReminder) bool {
		return !r.Notified
	})
	if err != nil {
		return nil, err
	}

	var messages []string
	logFile := filepath.Join(config.AppConfig.LogDir, "renewal.log")
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	logger := log.New(f, "", log.LstdFlags)

	for _, r := range reminders {
		p, err := s.store.GetPolicy(r.PolicyNo)
		if err != nil {
			continue
		}

		msg := fmt.Sprintf("【续保提醒】保单号 %s，投保人 %s，还有 %d 天到期（到期日 %s），请及时联系客户续保。业务员：%s",
			p.PolicyNo, p.Policyholder, r.DaysLeft, p.EndDate.Format("2006-01-02"), p.Agent)

		messages = append(messages, msg)
		logger.Println(msg)

		r.Notified = true
		r.NotifiedAt = time.Now()
		s.store.SaveReminder(r)
	}

	return messages, nil
}

func (s *Service) RenewPolicy(oldPolicyNo string, newStartDate time.Time, updates map[string]interface{}) (*models.Policy, error) {
	oldPolicy, err := s.store.GetPolicy(oldPolicyNo)
	if err != nil {
		return nil, err
	}

	if err := s.policyService.CheckLost(oldPolicyNo); err != nil {
		return nil, err
	}

	newPolicy := deepCopyPolicy(oldPolicy)
	newPolicy.ID = ""
	newPolicy.PolicyNo = ""
	newPolicy.PreviousPolicyNo = oldPolicyNo
	newPolicy.StartDate = newStartDate
	newPolicy.EndDate = newStartDate.AddDate(1, 0, 0)
	newPolicy.Status = models.StatusActive
	newPolicy.CreatedAt = time.Time{}
	newPolicy.UpdatedAt = time.Time{}
	newPolicy.NCDConsecutiveYears = oldPolicy.NCDConsecutiveYears + 1
	if newPolicy.NCDConsecutiveYears > 4 {
		newPolicy.NCDConsecutiveYears = 4
	}

	applyUpdates(newPolicy, updates)

	if err := s.policyService.Create(newPolicy); err != nil {
		return nil, err
	}

	return newPolicy, nil
}

func deepCopyPolicy(p *models.Policy) *models.Policy {
	data, _ := json.Marshal(p)
	var copy models.Policy
	json.Unmarshal(data, &copy)
	return &copy
}

func applyUpdates(p *models.Policy, updates map[string]interface{}) {
	for field, value := range updates {
		setField(p, field, value)
	}
}

func setField(p *models.Policy, field string, value interface{}) {
	switch field {
	case "policyholder":
		if v, ok := value.(string); ok {
			p.Policyholder = v
		}
	case "agent":
		if v, ok := value.(string); ok {
			p.Agent = v
		}
	case "remarks":
		if v, ok := value.(string); ok {
			p.Remarks = v
		}
	}
}

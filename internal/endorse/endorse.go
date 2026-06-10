package endorse

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"policycli/internal/models"
	"policycli/internal/policy"
	"policycli/internal/premium"
	"policycli/internal/storage"
)

type Service struct {
	store         *storage.Store
	policyService *policy.Service
}

func NewService(store *storage.Store, policyService *policy.Service) *Service {
	return &Service{store: store, policyService: policyService}
}

func (s *Service) CreateEndorsement(policyNo string, updates map[string]interface{}, reason, endorsedBy string, effectiveDate time.Time) (*models.Endorsement, error) {
	if err := s.policyService.CheckLost(policyNo); err != nil {
		return nil, err
	}

	original, err := s.store.GetPolicy(policyNo)
	if err != nil {
		return nil, err
	}

	if original.Status != models.StatusActive && original.Status != models.StatusEndorsed {
		return nil, fmt.Errorf("保单状态 %s 不能批改", original.Status)
	}

	afterSnapshot := deepCopyPolicy(original)
	applyUpdates(afterSnapshot, updates)

	diffs := calculateDiffs(original, afterSnapshot)
	if len(diffs) == 0 {
		return nil, errors.New("没有检测到字段变更")
	}

	needUnderwrite := false
	for _, d := range diffs {
		if models.CoreEndorseFields[d.Field] {
			needUnderwrite = true
			break
		}
	}

	endorsementNo := fmt.Sprintf("ED%s%04d", time.Now().Format("20060102"), getEndorseSeq(s.store, policyNo))

	status := "pending"
	if !needUnderwrite {
		status = "approved"
		afterSnapshot.Status = models.StatusEndorsed
		afterSnapshot.UpdatedAt = time.Now()
		if err := s.store.SavePolicy(afterSnapshot); err != nil {
			return nil, err
		}
	} else {
		original.Status = models.StatusPendingUW
		original.UpdatedAt = time.Now()
		if err := s.store.SavePolicy(original); err != nil {
			return nil, err
		}
	}

	endorsement := &models.Endorsement{
		ID:              fmt.Sprintf("end_%d", time.Now().UnixNano()),
		PolicyNo:        policyNo,
		EndorsementNo:   endorsementNo,
		EndorsementType: "general",
		Reason:          reason,
		EndorsedBy:      endorsedBy,
		EffectiveDate:   effectiveDate,
		CreatedAt:       time.Now(),
		Status:          status,
		BeforeSnapshot:  original,
		AfterSnapshot:   afterSnapshot,
		Diffs:           diffs,
		NeedUnderwrite:  needUnderwrite,
	}

	if status == "approved" {
		now := time.Now()
		endorsement.ApprovedAt = &now
		endorsement.ApprovedBy = endorsedBy
	}

	if err := s.store.SaveEndorsement(endorsement); err != nil {
		return nil, err
	}

	return endorsement, nil
}

func (s *Service) ApproveEndorsement(endorsementID, approvedBy string) (*models.Endorsement, error) {
	e, err := s.store.GetEndorsement(endorsementID)
	if err != nil {
		return nil, err
	}
	if e.Status != "pending" {
		return nil, fmt.Errorf("批改状态为 %s，无法审批", e.Status)
	}

	if err := s.policyService.CheckLost(e.PolicyNo); err != nil {
		return nil, err
	}

	now := time.Now()
	e.Status = "approved"
	e.ApprovedAt = &now
	e.ApprovedBy = approvedBy

	afterPolicy := e.AfterSnapshot
	afterPolicy.Status = models.StatusEndorsed
	afterPolicy.UpdatedAt = now

	if err := s.store.SavePolicy(afterPolicy); err != nil {
		return nil, err
	}

	if err := s.store.SaveEndorsement(e); err != nil {
		return nil, err
	}

	return e, nil
}

func (s *Service) RejectEndorsement(endorsementID, reason, rejectedBy string) (*models.Endorsement, error) {
	e, err := s.store.GetEndorsement(endorsementID)
	if err != nil {
		return nil, err
	}
	if e.Status != "pending" {
		return nil, fmt.Errorf("批改状态为 %s，无法拒绝", e.Status)
	}

	e.Status = "rejected"
	e.Reason = e.Reason + " | 拒绝原因: " + reason

	original := e.BeforeSnapshot
	original.Status = models.StatusActive
	original.UpdatedAt = time.Now()
	if err := s.store.SavePolicy(original); err != nil {
		return nil, err
	}

	if err := s.store.SaveEndorsement(e); err != nil {
		return nil, err
	}

	return e, nil
}

func (s *Service) ListByPolicy(policyNo string) ([]*models.Endorsement, error) {
	return s.store.ListEndorsementsByPolicy(policyNo)
}

func (s *Service) ListPending() ([]*models.Endorsement, error) {
	return s.store.ListEndorsements(func(e *models.Endorsement) bool {
		return e.Status == "pending"
	})
}

func getEndorseSeq(store *storage.Store, policyNo string) int {
	list, _ := store.ListEndorsementsByPolicy(policyNo)
	return len(list) + 1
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
	v := reflect.ValueOf(p).Elem()

	if strings.HasPrefix(field, "auto.") && p.AutoDetail != nil {
		detailField := strings.TrimPrefix(field, "auto.")
		setStructField(reflect.ValueOf(p.AutoDetail).Elem(), detailField, value)
		return
	}
	if strings.HasPrefix(field, "property.") && p.PropertyDetail != nil {
		detailField := strings.TrimPrefix(field, "property.")
		setStructField(reflect.ValueOf(p.PropertyDetail).Elem(), detailField, value)
		return
	}
	if strings.HasPrefix(field, "life.") && p.LifeDetail != nil {
		detailField := strings.TrimPrefix(field, "life.")
		setStructField(reflect.ValueOf(p.LifeDetail).Elem(), detailField, value)
		return
	}
	if strings.HasPrefix(field, "liability.") && p.LiabilityDetail != nil {
		detailField := strings.TrimPrefix(field, "liability.")
		setStructField(reflect.ValueOf(p.LiabilityDetail).Elem(), detailField, value)
		return
	}
	if strings.HasPrefix(field, "credit.") && p.CreditDetail != nil {
		detailField := strings.TrimPrefix(field, "credit.")
		setStructField(reflect.ValueOf(p.CreditDetail).Elem(), detailField, value)
		return
	}
	if strings.HasPrefix(field, "guarantee.") && p.GuaranteeDetail != nil {
		detailField := strings.TrimPrefix(field, "guarantee.")
		setStructField(reflect.ValueOf(p.GuaranteeDetail).Elem(), detailField, value)
		return
	}

	setStructField(v, field, value)
}

func setStructField(v reflect.Value, field string, value interface{}) {
	fieldName := toCamelCase(field)
	f := v.FieldByName(fieldName)
	if !f.IsValid() || !f.CanSet() {
		return
	}

	switch f.Kind() {
	case reflect.String:
		if s, ok := value.(string); ok {
			f.SetString(s)
		}
	case reflect.Int, reflect.Int64:
		switch v := value.(type) {
		case float64:
			f.SetInt(int64(v))
		case int:
			f.SetInt(int64(v))
		case int64:
			f.SetInt(v)
		}
	case reflect.Float64:
		switch v := value.(type) {
		case float64:
			f.SetFloat(v)
		case int:
			f.SetFloat(float64(v))
		}
	case reflect.Bool:
		if b, ok := value.(bool); ok {
			f.SetBool(b)
		}
	}
}

func calculateDiffs(before, after *models.Policy) []models.DiffField {
	var diffs []models.DiffField

	beforeMap := policyToMap(before)
	afterMap := policyToMap(after)

	allKeys := make(map[string]bool)
	for k := range beforeMap {
		allKeys[k] = true
	}
	for k := range afterMap {
		allKeys[k] = true
	}

	ignoredFields := map[string]bool{
		"updated_at": true,
		"status":     true,
	}

	for key := range allKeys {
		if ignoredFields[key] {
			continue
		}
		bv := beforeMap[key]
		av := afterMap[key]
		if !reflect.DeepEqual(bv, av) {
			diffs = append(diffs, models.DiffField{
				Field:    key,
				OldValue: bv,
				NewValue: av,
			})
		}
	}

	sort.Slice(diffs, func(i, j int) bool {
		return diffs[i].Field < diffs[j].Field
	})

	return diffs
}

func policyToMap(p *models.Policy) map[string]interface{} {
	data, _ := json.Marshal(p)
	var m map[string]interface{}
	json.Unmarshal(data, &m)

	result := make(map[string]interface{})
	flattenMap("", m, result)
	return result
}

func flattenMap(prefix string, m map[string]interface{}, result map[string]interface{}) {
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		if nested, ok := v.(map[string]interface{}); ok {
			flattenMap(key, nested, result)
		} else {
			result[key] = v
		}
	}
}

func toCamelCase(s string) string {
	parts := strings.Split(s, "_")
	for i := range parts {
		if i > 0 {
			parts[i] = strings.Title(parts[i])
		} else {
			parts[i] = strings.Title(parts[i])
		}
	}
	return strings.Join(parts, "")
}

func (s *Service) RecalcNCDOnClaim(policyNo, reason string) error {
	_, err := premium.RecalculateNCD(s.store, policyNo, reason)
	return err
}

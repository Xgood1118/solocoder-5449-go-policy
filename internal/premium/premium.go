package premium

import (
	"fmt"
	"math"
	"time"

	"policycli/internal/models"
	"policycli/internal/storage"
)

func CalculateNCDFactor(consecutiveYears int) float64 {
	switch {
	case consecutiveYears >= 4:
		return 0.5
	case consecutiveYears == 3:
		return 0.6
	case consecutiveYears == 2:
		return 0.7
	case consecutiveYears == 1:
		return 0.85
	default:
		return 1.0
	}
}

func CalculateAutoPremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.AutoDetail == nil {
		return nil, fmt.Errorf("auto policy detail required")
	}

	result := &models.PremiumCalcResult{
		TrafficViolFactor: 1.0,
		VehicleFactor:     1.0,
		AutoPricingFactor: 0.85,
	}

	ncdFactor := CalculateNCDFactor(p.NCDConsecutiveYears)
	result.NCDFactor = ncdFactor

	if p.AutoDetail.HasCompulsory {
		compulsory := p.AutoDetail.CompulsoryBase * ncdFactor * result.TrafficViolFactor
		result.CompulsoryPremium = math.Round(compulsory*100) / 100
	}

	if p.AutoDetail.HasCommercial {
		commercial := p.AutoDetail.CommercialBase * ncdFactor * result.VehicleFactor * result.AutoPricingFactor
		result.CommercialPremium = math.Round(commercial*100) / 100
	}

	result.BasePremium = result.CompulsoryPremium + result.CommercialPremium
	result.FinalPremium = result.BasePremium
	result.Tax = 0
	result.Total = result.FinalPremium + result.Tax

	return result, nil
}

func CalculatePropertyPremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.PropertyDetail == nil {
		return nil, fmt.Errorf("property policy detail required")
	}

	premium := p.PropertyDetail.InsuranceAmount * p.PropertyDetail.PremiumRate / 100
	if p.PropertyDetail.HasRider {
		premium *= 1.15
	}

	result := &models.PremiumCalcResult{
		BasePremium:  premium,
		FinalPremium: math.Round(premium*100) / 100,
		NCDFactor:    1.0,
	}
	result.Total = result.FinalPremium

	return result, nil
}

func CalculateLifePremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.LifeDetail == nil {
		return nil, fmt.Errorf("life policy detail required")
	}

	baseRate := 0.003
	switch p.LifeDetail.LifeSubType {
	case "critical_illness":
		baseRate = 0.008
	case "medical":
		baseRate = 0.005
	case "accident":
		baseRate = 0.002
	case "life":
		baseRate = 0.004
	}

	ageFactor := 1.0
	if p.LifeDetail.InsuredAge > 50 {
		ageFactor = 1.5
	} else if p.LifeDetail.InsuredAge > 40 {
		ageFactor = 1.2
	} else if p.LifeDetail.InsuredAge < 25 {
		ageFactor = 0.9
	}

	periodFactor := 1.0
	if p.LifeDetail.InsurancePeriod > 20 {
		periodFactor = 0.9
	} else if p.LifeDetail.InsurancePeriod > 10 {
		periodFactor = 0.95
	}

	annualPremium := p.LifeDetail.SumInsured * baseRate * ageFactor * periodFactor

	var payFactor float64
	switch p.LifeDetail.PaymentMethod {
	case models.PaySingle:
		payFactor = 1.0
	case models.PayYearly:
		payFactor = float64(p.LifeDetail.InsurancePeriod)
	case models.PayMonthly:
		payFactor = float64(p.LifeDetail.InsurancePeriod) * 12 * 1.05
	}

	result := &models.PremiumCalcResult{
		BasePremium:  annualPremium,
		FinalPremium: math.Round(annualPremium*100) / 100,
		NCDFactor:    1.0,
	}
	result.Total = math.Round(annualPremium*payFactor*100) / 100

	return result, nil
}

func CalculateLiabilityPremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.LiabilityDetail == nil {
		return nil, fmt.Errorf("liability policy detail required")
	}

	baseRate := 0.005
	switch p.LiabilityDetail.LiabilitySubType {
	case "employer":
		baseRate = 0.008
	case "product":
		baseRate = 0.003
	case "professional":
		baseRate = 0.01
	}

	premium := p.LiabilityDetail.LiabilityLimit * baseRate

	if p.LiabilityDetail.Deductible > 0 {
		deductRatio := p.LiabilityDetail.Deductible / p.LiabilityDetail.LiabilityLimit
		if deductRatio > 0.1 {
			premium *= 0.9
		}
	}

	result := &models.PremiumCalcResult{
		BasePremium:  premium,
		FinalPremium: math.Round(premium*100) / 100,
		NCDFactor:    1.0,
	}
	result.Total = result.FinalPremium

	return result, nil
}

func CalculateCreditPremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.CreditDetail == nil {
		return nil, fmt.Errorf("credit policy detail required")
	}

	rate := 0.015
	switch p.CreditDetail.GuaranteeType {
	case "mortgage":
		rate = 0.01
	case "guarantee_company":
		rate = 0.02
	}

	premium := p.CreditDetail.CreditAmount * rate

	result := &models.PremiumCalcResult{
		BasePremium:  premium,
		FinalPremium: math.Round(premium*100) / 100,
		NCDFactor:    1.0,
	}
	result.Total = result.FinalPremium

	return result, nil
}

func CalculateGuaranteePremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	if p.GuaranteeDetail == nil {
		return nil, fmt.Errorf("guarantee policy detail required")
	}

	rate := 0.012
	switch p.GuaranteeDetail.GuaranteeType {
	case "bid":
		rate = 0.005
	case "performance":
		rate = 0.01
	case "payment":
		rate = 0.015
	}

	premium := p.GuaranteeDetail.GuaranteedAmount * rate

	result := &models.PremiumCalcResult{
		BasePremium:  premium,
		FinalPremium: math.Round(premium*100) / 100,
		NCDFactor:    1.0,
	}
	result.Total = result.FinalPremium

	return result, nil
}

func CalculatePremium(p *models.Policy) (*models.PremiumCalcResult, error) {
	switch p.Type {
	case models.PolicyTypeAuto:
		return CalculateAutoPremium(p)
	case models.PolicyTypeProperty:
		return CalculatePropertyPremium(p)
	case models.PolicyTypeLife:
		return CalculateLifePremium(p)
	case models.PolicyTypeLiability:
		return CalculateLiabilityPremium(p)
	case models.PolicyTypeCredit:
		return CalculateCreditPremium(p)
	case models.PolicyTypeGuarantee:
		return CalculateGuaranteePremium(p)
	default:
		return nil, fmt.Errorf("unknown policy type: %s", p.Type)
	}
}

func RecalculateNCD(store *storage.Store, policyNo string, reason string) (*models.NCDRecord, error) {
	p, err := store.GetPolicy(policyNo)
	if err != nil {
		return nil, err
	}

	claims, err := store.ListClaimsByPolicy(policyNo)
	if err != nil {
		return nil, err
	}

	paidClaims := 0
	for _, c := range claims {
		if c.Status == "paid" || c.Status == "settled" {
			paidClaims++
		}
	}

	newConsecYears := p.NCDConsecutiveYears
	if paidClaims > 0 {
		newConsecYears = 0
	} else if newConsecYears < 4 {
		newConsecYears++
	}

	ncdFactor := CalculateNCDFactor(newConsecYears)

	record := &models.NCDRecord{
		ID:           fmt.Sprintf("ncd_%s_%d", policyNo, time.Now().UnixNano()),
		PolicyNo:     policyNo,
		PolicyYear:   p.StartDate.Year(),
		ConsecYears:  newConsecYears,
		NCFFactor:    ncdFactor,
		CalculatedAt: time.Now(),
		Reason:       reason,
		IsCurrent:    true,
	}

	oldRecords, _ := store.ListNCDRecordsByPolicy(policyNo)
	for _, r := range oldRecords {
		if r.IsCurrent {
			r.IsCurrent = false
			_ = store.SaveNCDRecord(r)
		}
	}

	if err := store.SaveNCDRecord(record); err != nil {
		return nil, err
	}

	p.NCDConsecutiveYears = newConsecYears
	p.NCDFactor = ncdFactor
	if err := store.SavePolicy(p); err != nil {
		return nil, err
	}

	return record, nil
}

func CalculateSurrender(p *models.Policy, surrenderDate time.Time) (*models.SurrenderResult, error) {
	result := &models.SurrenderResult{
		PolicyNo:      p.PolicyNo,
		SurrenderDate: surrenderDate,
		PaidPremium:   p.TotalPremium,
	}

	isLongTerm := false
	if p.Type == models.PolicyTypeLife && p.LifeDetail != nil {
		isLongTerm = p.LifeDetail.IsLongTerm || p.LifeDetail.InsurancePeriod > 1
	}

	if isLongTerm && p.LifeDetail != nil && len(p.LifeDetail.CashValueTable) > 0 {
		yearsPassed := int(surrenderDate.Sub(p.StartDate).Hours() / 24 / 365)
		if yearsPassed < 0 {
			yearsPassed = 0
		}

		cashValue := 0.0
		for year, value := range p.LifeDetail.CashValueTable {
			if year <= yearsPassed && value > cashValue {
				cashValue = value
			}
		}

		if cashValue == 0 {
			cashValue = p.TotalPremium * 0.3
		}

		result.CashValue = math.Round(cashValue*100) / 100
		result.HandlingFee = 10.0
		result.RefundAmount = math.Round((cashValue - result.HandlingFee)*100) / 100
		result.CalculationBasis = "cash_value"
	} else {
		totalDays := p.EndDate.Sub(p.StartDate).Hours() / 24
		passedDays := surrenderDate.Sub(p.StartDate).Hours() / 24

		if passedDays < 0 {
			passedDays = 0
		}
		if passedDays > totalDays {
			passedDays = totalDays
		}

		unearnedRatio := 1.0
		if totalDays > 0 {
			unearnedRatio = (totalDays - passedDays) / totalDays
		}

		unearnedPremium := p.TotalPremium * unearnedRatio
		handlingFee := unearnedPremium * 0.3

		result.UnearnedPremium = math.Round(unearnedPremium*100) / 100
		result.HandlingFee = math.Round(handlingFee*100) / 100
		result.RefundAmount = math.Round((unearnedPremium - handlingFee)*100) / 100
		result.CalculationBasis = "short_term_pro_rata"
	}

	return result, nil
}

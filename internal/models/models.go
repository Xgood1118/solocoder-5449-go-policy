package models

import "time"

type PolicyType string

const (
	PolicyTypeAuto     PolicyType = "auto"
	PolicyTypeProperty PolicyType = "property"
	PolicyTypeLife     PolicyType = "life"
	PolicyTypeLiability PolicyType = "liability"
	PolicyTypeCredit   PolicyType = "credit"
	PolicyTypeGuarantee PolicyType = "guarantee"
)

type PolicyStatus string

const (
	StatusActive    PolicyStatus = "active"
	StatusExpired   PolicyStatus = "expired"
	StatusSurrender PolicyStatus = "surrendered"
	StatusClaimed   PolicyStatus = "claimed"
	StatusEndorsed  PolicyStatus = "endorsed"
	StatusLost      PolicyStatus = "lost"
	StatusPendingUW PolicyStatus = "pending_uw"
)

type PaymentMethod string

const (
	PaySingle   PaymentMethod = "single"
	PayYearly   PaymentMethod = "yearly"
	PayMonthly  PaymentMethod = "monthly"
)

type Beneficiary struct {
	Name     string  `json:"name"`
	IDNumber string  `json:"id_number"`
	Ratio    float64 `json:"ratio"`
	Relation string  `json:"relation"`
}

type AutoPolicyDetail struct {
	PlateNumber    string  `json:"plate_number"`
	VehicleType    string  `json:"vehicle_type"`
	BrandModel     string  `json:"brand_model"`
	OwnerName      string  `json:"owner_name"`
	OwnerID        string  `json:"owner_id"`
	FrameNumber    string  `json:"frame_number"`
	EngineNumber   string  `json:"engine_number"`
	VIN            string  `json:"vin"`
	LastYearClaims int     `json:"last_year_claims"`
	IsNewVehicle   bool    `json:"is_new_vehicle"`
	HasCompulsory  bool    `json:"has_compulsory"`
	HasCommercial  bool    `json:"has_commercial"`
	CompulsoryBase float64 `json:"compulsory_base"`
	CommercialBase float64 `json:"commercial_base"`
}

type PropertyPolicyDetail struct {
	SubjectAddress   string            `json:"subject_address"`
	SubjectDetails   string            `json:"subject_details"`
	InsuranceAmount  float64           `json:"insurance_amount"`
	PremiumRate      float64           `json:"premium_rate"`
	HasRider         bool              `json:"has_rider"`
	PropertySubType  string            `json:"property_sub_type"`
	RiderDetails     map[string]string `json:"rider_details"`
}

type LifePolicyDetail struct {
	InsuredName      string          `json:"insured_name"`
	InsuredID        string          `json:"insured_id"`
	InsuredAge       int             `json:"insured_age"`
	InsuredGender    string          `json:"insured_gender"`
	Beneficiaries    []Beneficiary   `json:"beneficiaries"`
	PaymentMethod    PaymentMethod   `json:"payment_method"`
	SumInsured       float64         `json:"sum_insured"`
	InsurancePeriod  int             `json:"insurance_period_years"`
	WaitingPeriodDays int            `json:"waiting_period_days"`
	LifeSubType      string          `json:"life_sub_type"`
	CashValueTable   map[int]float64 `json:"cash_value_table"`
	IsLongTerm       bool            `json:"is_long_term"`
}

type LiabilityPolicyDetail struct {
	LiabilityLimit      float64 `json:"liability_limit"`
	AggregateLimit      float64 `json:"aggregate_limit"`
	Deductible          float64 `json:"deductible"`
	ApplicableLaw       string  `json:"applicable_law"`
	LiabilitySubType    string  `json:"liability_sub_type"`
}

type CreditPolicyDetail struct {
	CreditSubject string  `json:"credit_subject"`
	CreditAmount  float64 `json:"credit_amount"`
	GuaranteeType string  `json:"guarantee_type"`
	RecoveryClause string `json:"recovery_clause"`
}

type GuaranteePolicyDetail struct {
	Guarantor       string  `json:"guarantor"`
	GuaranteedAmount float64 `json:"guaranteed_amount"`
	GuaranteeType   string  `json:"guarantee_type"`
	RecoveryClause  string  `json:"recovery_clause"`
}

type Policy struct {
	ID              string                 `json:"id"`
	PolicyNo        string                 `json:"policy_no"`
	Type            PolicyType             `json:"type"`
	Status          PolicyStatus           `json:"status"`
	Policyholder    string                 `json:"policyholder"`
	PolicyholderID  string                 `json:"policyholder_id"`
	Agent           string                 `json:"agent"`
	StartDate       time.Time              `json:"start_date"`
	EndDate         time.Time              `json:"end_date"`
	Premium         float64                `json:"premium"`
	Tax             float64                `json:"tax"`
	TotalPremium    float64                `json:"total_premium"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	EffectiveDate   time.Time              `json:"effective_date"`
	PreviousPolicyNo string                `json:"previous_policy_no"`
	AutoDetail      *AutoPolicyDetail      `json:"auto_detail,omitempty"`
	PropertyDetail  *PropertyPolicyDetail  `json:"property_detail,omitempty"`
	LifeDetail      *LifePolicyDetail      `json:"life_detail,omitempty"`
	LiabilityDetail *LiabilityPolicyDetail `json:"liability_detail,omitempty"`
	CreditDetail    *CreditPolicyDetail    `json:"credit_detail,omitempty"`
	GuaranteeDetail *GuaranteePolicyDetail `json:"guarantee_detail,omitempty"`
	NCDConsecutiveYears int                `json:"ncd_consecutive_years"`
	NCDFactor       float64                `json:"ncd_factor"`
	Remarks         string                 `json:"remarks"`
}

type DiffField struct {
	Field    string      `json:"field"`
	OldValue interface{} `json:"old_value"`
	NewValue interface{} `json:"new_value"`
}

type Endorsement struct {
	ID              string      `json:"id"`
	PolicyNo        string      `json:"policy_no"`
	EndorsementNo   string      `json:"endorsement_no"`
	EndorsementType string      `json:"endorsement_type"`
	Reason          string      `json:"reason"`
	EndorsedBy      string      `json:"endorsed_by"`
	EffectiveDate   time.Time   `json:"effective_date"`
	CreatedAt       time.Time   `json:"created_at"`
	ApprovedAt      *time.Time  `json:"approved_at"`
	ApprovedBy      string      `json:"approved_by"`
	Status          string      `json:"status"`
	BeforeSnapshot  *Policy     `json:"before_snapshot"`
	AfterSnapshot   *Policy     `json:"after_snapshot"`
	Diffs           []DiffField `json:"diffs"`
	NeedUnderwrite  bool        `json:"need_underwrite"`
	PdfPath         string      `json:"pdf_path"`
}

type Claim struct {
	ID            string    `json:"id"`
	ClaimNo       string    `json:"claim_no"`
	PolicyNo      string    `json:"policy_no"`
	ReportedDate  time.Time `json:"reported_date"`
	AccidentDate  time.Time `json:"accident_date"`
	AccidentDesc  string    `json:"accident_desc"`
	ClaimAmount   float64   `json:"claim_amount"`
	PaidAmount    float64   `json:"paid_amount"`
	Status        string    `json:"status"`
	Claimant      string    `json:"claimant"`
	ClaimantPhone string    `json:"claimant_phone"`
	Remarks       string    `json:"remarks"`
}

type RenewalReminder struct {
	ID           string    `json:"id"`
	PolicyNo     string    `json:"policy_no"`
	ReminderDate time.Time `json:"reminder_date"`
	DaysLeft     int       `json:"days_left"`
	Notified     bool      `json:"notified"`
	NotifiedAt   time.Time `json:"notified_at"`
}

type PremiumCalcResult struct {
	BasePremium     float64 `json:"base_premium"`
	NCDFactor       float64 `json:"ncd_factor"`
	TrafficViolFactor float64 `json:"traffic_viol_factor"`
	VehicleFactor   float64 `json:"vehicle_factor"`
	AutoPricingFactor float64 `json:"auto_pricing_factor"`
	FinalPremium    float64 `json:"final_premium"`
	CompulsoryPremium float64 `json:"compulsory_premium"`
	CommercialPremium float64 `json:"commercial_premium"`
	Tax             float64 `json:"tax"`
	Total           float64 `json:"total"`
}

type NCDRecord struct {
	ID           string    `json:"id"`
	PolicyNo     string    `json:"policy_no"`
	PolicyYear   int       `json:"policy_year"`
	ConsecYears  int       `json:"consec_years"`
	NCFFactor    float64   `json:"ncd_factor"`
	CalculatedAt time.Time `json:"calculated_at"`
	Reason       string    `json:"reason"`
	IsCurrent    bool      `json:"is_current"`
}

type SurrenderResult struct {
	PolicyNo         string    `json:"policy_no"`
	SurrenderDate    time.Time `json:"surrender_date"`
	PaidPremium      float64   `json:"paid_premium"`
	UnearnedPremium  float64   `json:"unearned_premium"`
	HandlingFee      float64   `json:"handling_fee"`
	CashValue        float64   `json:"cash_value"`
	RefundAmount     float64   `json:"refund_amount"`
	CalculationBasis string    `json:"calculation_basis"`
	PdfPath          string    `json:"pdf_path"`
}

var CoreEndorseFields = map[string]bool{
	"insurance_amount":  true,
	"subject_address":   true,
	"subject_details":   true,
	"sum_insured":       true,
	"liability_limit":   true,
	"aggregate_limit":   true,
	"deductible":        true,
	"beneficiaries":     true,
	"vehicle_type":      true,
	"brand_model":       true,
	"frame_number":      true,
	"vin":               true,
	"credit_amount":     true,
	"guaranteed_amount": true,
	"is_new_vehicle":    true,
}

package pdfdoc

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/jung-kurt/gofpdf"
	"policycli/internal/config"
	"policycli/internal/models"
)

type Generator struct {
	archiveDir string
}

func NewGenerator(cfg *config.Config) *Generator {
	return &Generator{archiveDir: cfg.ArchiveDir}
}

func (g *Generator) GenerateEndorsementPDF(e *models.Endorsement) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Policy Endorsement Certificate")
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(40, 6, fmt.Sprintf("Endorsement No: %s", e.EndorsementNo))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Policy No: %s", e.PolicyNo))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Endorsement Type: %s", e.EndorsementType))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Effective Date: %s", e.EffectiveDate.Format("2006-01-02")))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Endorsed By: %s", e.EndorsedBy))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Status: %s", e.Status))
	pdf.Ln(10)

	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(40, 8, "Reason:")
	pdf.Ln(8)
	pdf.SetFont("Arial", "", 10)
	pdf.MultiCell(0, 6, e.Reason, "", "", false)
	pdf.Ln(5)

	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(40, 8, "Changes:")
	pdf.Ln(8)

	pdf.SetFont("Arial", "B", 9)
	pdf.Cell(60, 6, "Field")
	pdf.Cell(60, 6, "Old Value")
	pdf.Cell(60, 6, "New Value")
	pdf.Ln(6)

	pdf.SetFont("Arial", "", 9)
	for _, d := range e.Diffs {
		oldStr := fmt.Sprintf("%v", d.OldValue)
		newStr := fmt.Sprintf("%v", d.NewValue)
		if len(oldStr) > 30 {
			oldStr = oldStr[:30] + "..."
		}
		if len(newStr) > 30 {
			newStr = newStr[:30] + "..."
		}
		pdf.Cell(60, 5, d.Field)
		pdf.Cell(60, 5, oldStr)
		pdf.Cell(60, 5, newStr)
		pdf.Ln(5)
	}

	pdf.Ln(20)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(40, 6, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))
	pdf.Ln(20)

	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 5, "This document is electronically generated and valid without a physical signature.")
	pdf.Ln(5)
	pdf.Cell(0, 5, "Archived for compliance purposes.")

	filename := fmt.Sprintf("endorsement_%s_%s.pdf", e.PolicyNo, e.EndorsementNo)
	filepath := filepath.Join(g.archiveDir, filename)

	if err := pdf.OutputFileAndClose(filepath); err != nil {
		return "", fmt.Errorf("generate pdf: %w", err)
	}

	return filepath, nil
}

func (g *Generator) GenerateSurrenderPDF(p *models.Policy, result *models.SurrenderResult) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Policy Surrender Confirmation")
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(40, 6, fmt.Sprintf("Policy No: %s", p.PolicyNo))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Policyholder: %s", p.Policyholder))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Policy Type: %s", p.Type))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Surrender Date: %s", result.SurrenderDate.Format("2006-01-02")))
	pdf.Ln(10)

	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(40, 8, "Surrender Calculation:")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(60, 6, "Paid Premium:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", result.PaidPremium))
	pdf.Ln(6)

	if result.CalculationBasis == "cash_value" {
		pdf.Cell(60, 6, "Cash Value:")
		pdf.Cell(40, 6, fmt.Sprintf("%.2f", result.CashValue))
		pdf.Ln(6)
	} else {
		pdf.Cell(60, 6, "Unearned Premium:")
		pdf.Cell(40, 6, fmt.Sprintf("%.2f", result.UnearnedPremium))
		pdf.Ln(6)
	}

	pdf.Cell(60, 6, "Handling Fee:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", result.HandlingFee))
	pdf.Ln(8)

	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(60, 6, "Refund Amount:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", result.RefundAmount))
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 9)
	pdf.Cell(40, 6, fmt.Sprintf("Calculation Basis: %s", result.CalculationBasis))
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 9)
	pdf.Cell(40, 6, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))

	pdf.Ln(20)
	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 5, "This document is electronically generated and valid without a physical signature.")
	pdf.Ln(5)
	pdf.Cell(0, 5, "Archived for compliance purposes.")

	filename := fmt.Sprintf("surrender_%s.pdf", p.PolicyNo)
	filepath := filepath.Join(g.archiveDir, filename)

	if err := pdf.OutputFileAndClose(filepath); err != nil {
		return "", fmt.Errorf("generate pdf: %w", err)
	}

	return filepath, nil
}

func (g *Generator) GeneratePolicyPDF(p *models.Policy) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Insurance Policy")
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(40, 6, fmt.Sprintf("Policy No: %s", p.PolicyNo))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Policy Type: %s", p.Type))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Status: %s", p.Status))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Policyholder: %s", p.Policyholder))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Agent: %s", p.Agent))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Effective Date: %s", p.EffectiveDate.Format("2006-01-02")))
	pdf.Ln(6)
	pdf.Cell(40, 6, fmt.Sprintf("Expiry Date: %s", p.EndDate.Format("2006-01-02")))
	pdf.Ln(10)

	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(40, 8, "Premium Summary:")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(60, 6, "Base Premium:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", p.Premium))
	pdf.Ln(6)
	pdf.Cell(60, 6, "Tax:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", p.Tax))
	pdf.Ln(6)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(60, 6, "Total:")
	pdf.Cell(40, 6, fmt.Sprintf("%.2f", p.TotalPremium))
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 9)
	pdf.Cell(40, 6, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))

	pdf.Ln(20)
	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 5, "This document is electronically generated and valid without a physical signature.")
	pdf.Ln(5)
	pdf.Cell(0, 5, "Archived for compliance purposes.")

	filename := fmt.Sprintf("policy_%s.pdf", p.PolicyNo)
	filepath := filepath.Join(g.archiveDir, filename)

	if err := pdf.OutputFileAndClose(filepath); err != nil {
		return "", fmt.Errorf("generate pdf: %w", err)
	}

	return filepath, nil
}

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"policycli/internal/models"
)

var policyCmd = &cobra.Command{
	Use:   "policy",
	Short: "保单管理",
	Long:  "保单的增删改查、状态管理、批改、续保、退保等操作",
}

var policyListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出保单",
	Run: func(cmd *cobra.Command, args []string) {
		pType, _ := cmd.Flags().GetString("type")
		status, _ := cmd.Flags().GetString("status")
		agent, _ := cmd.Flags().GetString("agent")
		keyword, _ := cmd.Flags().GetString("keyword")

		policies, err := policyService.List(pType, status, agent, keyword)
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"保单号", "类型", "状态", "投保人", "业务员", "生效日期", "到期日期", "总保费"})

		for _, p := range policies {
			table.Append([]string{
				p.PolicyNo,
				string(p.Type),
				string(p.Status),
				p.Policyholder,
				p.Agent,
				p.StartDate.Format("2006-01-02"),
				p.EndDate.Format("2006-01-02"),
				fmt.Sprintf("%.2f", p.TotalPremium),
			})
		}

		table.SetFooter([]string{"", "", "", "", "", "", "合计", fmt.Sprintf("%d 条", len(policies))})
		table.Render()
	},
}

var policyShowCmd = &cobra.Command{
	Use:   "show [policy-no]",
	Short: "查看保单详情",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		p, err := policyService.Get(policyNo)
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		data, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(data))
	},
}

var policyCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建保单",
	Run: func(cmd *cobra.Command, args []string) {
		pType, _ := cmd.Flags().GetString("type")
		holder, _ := cmd.Flags().GetString("holder")
		holderID, _ := cmd.Flags().GetString("holder-id")
		agent, _ := cmd.Flags().GetString("agent")
		startDateStr, _ := cmd.Flags().GetString("start-date")
		amount, _ := cmd.Flags().GetFloat64("amount")

		var startDate time.Time
		if startDateStr != "" {
			var err error
			startDate, err = time.Parse("2006-01-02", startDateStr)
			if err != nil {
				fmt.Printf("日期格式错误: %v\n", err)
				return
			}
		} else {
			startDate = time.Now()
		}

		p := &models.Policy{
			Type:           models.PolicyType(pType),
			Policyholder:   holder,
			PolicyholderID: holderID,
			Agent:          agent,
			StartDate:      startDate,
			EndDate:        startDate.AddDate(1, 0, 0),
		}

		switch p.Type {
		case models.PolicyTypeAuto:
			plate, _ := cmd.Flags().GetString("plate")
			brand, _ := cmd.Flags().GetString("brand")
			claims, _ := cmd.Flags().GetInt("last-claims")
			isNew, _ := cmd.Flags().GetBool("new-vehicle")
			compBase, _ := cmd.Flags().GetFloat64("compulsory-base")
			commBase, _ := cmd.Flags().GetFloat64("commercial-base")

			p.AutoDetail = &models.AutoPolicyDetail{
				PlateNumber:    plate,
				BrandModel:     brand,
				OwnerName:      holder,
				OwnerID:        holderID,
				LastYearClaims: claims,
				IsNewVehicle:   isNew,
				HasCompulsory:  compBase > 0,
				HasCommercial:  commBase > 0,
				CompulsoryBase: compBase,
				CommercialBase: commBase,
			}
			p.NCDConsecutiveYears = 0

		case models.PolicyTypeProperty:
			addr, _ := cmd.Flags().GetString("address")
			rate, _ := cmd.Flags().GetFloat64("rate")
			hasRider, _ := cmd.Flags().GetBool("has-rider")

			p.PropertyDetail = &models.PropertyPolicyDetail{
				SubjectAddress:  addr,
				InsuranceAmount: amount,
				PremiumRate:     rate,
				HasRider:        hasRider,
				PropertySubType: "home",
			}

		case models.PolicyTypeLife:
			insuredName, _ := cmd.Flags().GetString("insured-name")
			insuredAge, _ := cmd.Flags().GetInt("insured-age")
			payMethod, _ := cmd.Flags().GetString("pay-method")
			period, _ := cmd.Flags().GetInt("period")
			subType, _ := cmd.Flags().GetString("sub-type")

			p.LifeDetail = &models.LifePolicyDetail{
				InsuredName:       insuredName,
				InsuredAge:        insuredAge,
				SumInsured:        amount,
				PaymentMethod:     models.PaymentMethod(payMethod),
				InsurancePeriod:   period,
				LifeSubType:       subType,
				WaitingPeriodDays: 90,
				IsLongTerm:        period > 1,
				CashValueTable:    make(map[int]float64),
			}

		case models.PolicyTypeLiability:
			limit, _ := cmd.Flags().GetFloat64("limit")
			aggregate, _ := cmd.Flags().GetFloat64("aggregate")
			deductible, _ := cmd.Flags().GetFloat64("deductible")
			subType, _ := cmd.Flags().GetString("sub-type")

			p.LiabilityDetail = &models.LiabilityPolicyDetail{
				LiabilityLimit:   limit,
				AggregateLimit:   aggregate,
				Deductible:       deductible,
				LiabilitySubType: subType,
				ApplicableLaw:    "中华人民共和国保险法",
			}

		case models.PolicyTypeCredit:
			subject, _ := cmd.Flags().GetString("credit-subject")
			guarantee, _ := cmd.Flags().GetString("guarantee-type")

			p.CreditDetail = &models.CreditPolicyDetail{
				CreditSubject:  subject,
				CreditAmount:   amount,
				GuaranteeType:  guarantee,
				RecoveryClause: "按合同约定追偿",
			}

		case models.PolicyTypeGuarantee:
			guarantor, _ := cmd.Flags().GetString("guarantor")
			guarType, _ := cmd.Flags().GetString("guarantee-type")

			p.GuaranteeDetail = &models.GuaranteePolicyDetail{
				Guarantor:        guarantor,
				GuaranteedAmount: amount,
				GuaranteeType:    guarType,
				RecoveryClause:   "按合同约定追偿",
			}
		}

		if err := policyService.Create(p); err != nil {
			fmt.Printf("创建失败: %v\n", err)
			return
		}

		fmt.Printf("保单创建成功! 保单号: %s, 总保费: %.2f\n", p.PolicyNo, p.TotalPremium)
	},
}

var policyUpdateCmd = &cobra.Command{
	Use:   "update [policy-no]",
	Short: "更新保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		p, err := policyService.Get(policyNo)
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		if agent, _ := cmd.Flags().GetString("agent"); agent != "" {
			p.Agent = agent
		}
		if remarks, _ := cmd.Flags().GetString("remarks"); remarks != "" {
			p.Remarks = remarks
		}

		if err := policyService.Update(p); err != nil {
			fmt.Printf("更新失败: %v\n", err)
			return
		}

		fmt.Println("保单更新成功")
	},
}

var policyEndorseCmd = &cobra.Command{
	Use:   "endorse [policy-no]",
	Short: "批改保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		reason, _ := cmd.Flags().GetString("reason")
		endorsedBy, _ := cmd.Flags().GetString("by")
		effDateStr, _ := cmd.Flags().GetString("effective-date")
		fieldsStr, _ := cmd.Flags().GetString("fields")

		effDate := time.Now()
		if effDateStr != "" {
			var err error
			effDate, err = time.Parse("2006-01-02", effDateStr)
			if err != nil {
				fmt.Printf("生效日期格式错误: %v\n", err)
				return
			}
		}

		updates := make(map[string]interface{})
		if fieldsStr != "" {
			pairs := strings.Split(fieldsStr, ",")
			for _, pair := range pairs {
				kv := strings.SplitN(pair, "=", 2)
				if len(kv) == 2 {
					key := strings.TrimSpace(kv[0])
					val := strings.TrimSpace(kv[1])
					if f, err := strconv.ParseFloat(val, 64); err == nil {
						updates[key] = f
					} else if b, err := strconv.ParseBool(val); err == nil {
						updates[key] = b
					} else {
						updates[key] = val
					}
				}
			}
		}

		e, err := endorseService.CreateEndorsement(policyNo, updates, reason, endorsedBy, effDate)
		if err != nil {
			fmt.Printf("批改失败: %v\n", err)
			return
		}

		fmt.Printf("批改提交成功! 批单号: %s, 状态: %s, 需要核保: %v\n",
			e.EndorsementNo, e.Status, e.NeedUnderwrite)

		if e.NeedUnderwrite {
			fmt.Println("提示: 该批改涉及核心字段变更，需核保员审批后生效")
		}
	},
}

var policyEndorseApproveCmd = &cobra.Command{
	Use:   "approve [endorsement-id]",
	Short: "审批通过批改",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		endorseID := args[0]
		approvedBy, _ := cmd.Flags().GetString("by")

		e, err := endorseService.ApproveEndorsement(endorseID, approvedBy)
		if err != nil {
			fmt.Printf("审批失败: %v\n", err)
			return
		}

		fmt.Printf("批改审批通过! 批单号: %s\n", e.EndorsementNo)

		if pdfGen != nil {
			pdfPath, err := pdfGen.GenerateEndorsementPDF(e)
			if err == nil {
				fmt.Printf("PDF 凭证已生成: %s\n", pdfPath)
			}
		}
	},
}

var policyEndorsePendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "列出待核保批改",
	Run: func(cmd *cobra.Command, args []string) {
		list, err := endorseService.ListPending()
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"批改ID", "批单号", "保单号", "批改类型", "批改人", "提交时间", "状态"})

		for _, e := range list {
			table.Append([]string{
				e.ID,
				e.EndorsementNo,
				e.PolicyNo,
				e.EndorsementType,
				e.EndorsedBy,
				e.CreatedAt.Format("2006-01-02 15:04"),
				e.Status,
			})
		}

		table.Render()
		fmt.Printf("共 %d 条待核保批改\n", len(list))
	},
}

var policyRenewCmd = &cobra.Command{
	Use:   "renew [policy-no]",
	Short: "续保保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		oldPolicyNo := args[0]
		startDateStr, _ := cmd.Flags().GetString("start-date")

		startDate := time.Now()
		if startDateStr != "" {
			var err error
			startDate, err = time.Parse("2006-01-02", startDateStr)
			if err != nil {
				fmt.Printf("日期格式错误: %v\n", err)
				return
			}
		}

		updates := make(map[string]interface{})
		if agent, _ := cmd.Flags().GetString("agent"); agent != "" {
			updates["agent"] = agent
		}

		newPolicy, err := renewService.RenewPolicy(oldPolicyNo, startDate, updates)
		if err != nil {
			fmt.Printf("续保失败: %v\n", err)
			return
		}

		fmt.Printf("续保成功! 新保单号: %s, 原保单号: %s, 总保费: %.2f\n",
			newPolicy.PolicyNo, oldPolicyNo, newPolicy.TotalPremium)
	},
}

var policySurrenderCmd = &cobra.Command{
	Use:   "surrender [policy-no]",
	Short: "退保",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		dateStr, _ := cmd.Flags().GetString("date")

		surrenderDate := time.Now()
		if dateStr != "" {
			var err error
			surrenderDate, err = time.Parse("2006-01-02", dateStr)
			if err != nil {
				fmt.Printf("日期格式错误: %v\n", err)
				return
			}
		}

		result, err := policyService.Surrender(policyNo, surrenderDate)
		if err != nil {
			fmt.Printf("退保失败: %v\n", err)
			return
		}

		fmt.Printf("退保成功! 保单号: %s\n", policyNo)
		fmt.Printf("  已交保费: %.2f\n", result.PaidPremium)
		fmt.Printf("  计算方式: %s\n", result.CalculationBasis)
		if result.CalculationBasis == "cash_value" {
			fmt.Printf("  现金价值: %.2f\n", result.CashValue)
		} else {
			fmt.Printf("  未到期保费: %.2f\n", result.UnearnedPremium)
		}
		fmt.Printf("  手续费: %.2f\n", result.HandlingFee)
		fmt.Printf("  应退金额: %.2f\n", result.RefundAmount)

		if pdfGen != nil {
			p, _ := policyService.Get(policyNo)
			pdfPath, err := pdfGen.GenerateSurrenderPDF(p, result)
			if err == nil {
				fmt.Printf("  PDF 凭证: %s\n", pdfPath)
			}
		}
	},
}

var policyLostCmd = &cobra.Command{
	Use:   "lost [policy-no]",
	Short: "挂失保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		if err := policyService.ReportLost(policyNo); err != nil {
			fmt.Printf("挂失失败: %v\n", err)
			return
		}
		fmt.Printf("保单 %s 已挂失\n", policyNo)
	},
}

var policyUnlostCmd = &cobra.Command{
	Use:   "unlost [policy-no]",
	Short: "解挂保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		if err := policyService.UnreportLost(policyNo); err != nil {
			fmt.Printf("解挂失败: %v\n", err)
			return
		}
		fmt.Printf("保单 %s 已解挂\n", policyNo)
	},
}

var policyRepairCmd = &cobra.Command{
	Use:   "repair",
	Short: "修复数据库",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("开始修复数据库...")
		reports, err := store.Repair()
		if err != nil {
			fmt.Printf("修复失败: %v\n", err)
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Bucket", "总记录数", "损坏数", "已清理", "损坏Key"})

		hasCorrupt := false
		for _, r := range reports {
			corruptKeys := ""
			if len(r.CorruptKeys) > 0 {
				hasCorrupt = true
				corruptKeys = strings.Join(r.CorruptKeys, ", ")
				if len(corruptKeys) > 50 {
					corruptKeys = corruptKeys[:50] + "..."
				}
			}
			table.Append([]string{
				r.BucketName,
				fmt.Sprintf("%d", r.TotalRecords),
				fmt.Sprintf("%d", r.CorruptRecords),
				fmt.Sprintf("%d", r.RepairedRecords),
				corruptKeys,
			})
		}

		table.Render()

		if hasCorrupt {
			fmt.Println("\n注意: 发现并清理了损坏记录，建议检查业务数据完整性")
		} else {
			fmt.Println("\n数据库完整性检查通过，未发现损坏记录")
		}
	},
}

var policyRemindCmd = &cobra.Command{
	Use:   "remind",
	Short: "生成并发送续保提醒",
	Run: func(cmd *cobra.Command, args []string) {
		_, err := renewService.CheckAndGenerateReminders()
		if err != nil {
			fmt.Printf("生成提醒失败: %v\n", err)
			return
		}

		messages, err := renewService.SendReminders()
		if err != nil {
			fmt.Printf("发送提醒失败: %v\n", err)
			return
		}

		if len(messages) == 0 {
			fmt.Println("没有需要发送的续保提醒")
			return
		}

		fmt.Printf("共发送 %d 条续保提醒:\n", len(messages))
		for _, msg := range messages {
			fmt.Printf("  - %s\n", msg)
		}
	},
}

func init() {
	rootCmd.AddCommand(policyCmd)
	policyCmd.AddCommand(policyListCmd)
	policyCmd.AddCommand(policyShowCmd)
	policyCmd.AddCommand(policyCreateCmd)
	policyCmd.AddCommand(policyUpdateCmd)
	policyCmd.AddCommand(policyEndorseCmd)
	policyCmd.AddCommand(policyEndorseApproveCmd)
	policyCmd.AddCommand(policyEndorsePendingCmd)
	policyCmd.AddCommand(policyRenewCmd)
	policyCmd.AddCommand(policySurrenderCmd)
	policyCmd.AddCommand(policyLostCmd)
	policyCmd.AddCommand(policyUnlostCmd)
	policyCmd.AddCommand(policyRepairCmd)
	policyCmd.AddCommand(policyRemindCmd)

	policyListCmd.Flags().String("type", "", "保单类型")
	policyListCmd.Flags().String("status", "", "保单状态")
	policyListCmd.Flags().String("agent", "", "业务员")
	policyListCmd.Flags().String("keyword", "", "关键词搜索")

	policyCreateCmd.Flags().String("type", "auto", "保单类型")
	policyCreateCmd.Flags().String("holder", "", "投保人姓名")
	policyCreateCmd.Flags().String("holder-id", "", "投保人身份证号")
	policyCreateCmd.Flags().String("agent", "", "业务员")
	policyCreateCmd.Flags().String("start-date", "", "生效日期 (YYYY-MM-DD)")
	policyCreateCmd.Flags().Float64("amount", 100000, "保额/保险金额")

	policyCreateCmd.Flags().String("plate", "", "车牌号 (车险)")
	policyCreateCmd.Flags().String("brand", "", "品牌型号 (车险)")
	policyCreateCmd.Flags().Int("last-claims", 0, "上年出险次数 (车险)")
	policyCreateCmd.Flags().Bool("new-vehicle", false, "是否新车 (车险)")
	policyCreateCmd.Flags().Float64("compulsory-base", 950, "交强险基准保费 (车险)")
	policyCreateCmd.Flags().Float64("commercial-base", 2000, "商业险基准保费 (车险)")

	policyCreateCmd.Flags().String("address", "", "保险标的地址 (财产险)")
	policyCreateCmd.Flags().Float64("rate", 0.5, "保费费率 (财产险, %)")
	policyCreateCmd.Flags().Bool("has-rider", false, "是否有附加险 (财产险)")

	policyCreateCmd.Flags().String("insured-name", "", "被保人姓名 (人身险)")
	policyCreateCmd.Flags().Int("insured-age", 30, "被保人年龄 (人身险)")
	policyCreateCmd.Flags().String("pay-method", "yearly", "缴费方式 (人身险): single/yearly/monthly")
	policyCreateCmd.Flags().Int("period", 1, "保险期间年数 (人身险)")
	policyCreateCmd.Flags().String("sub-type", "life", "子类型")

	policyCreateCmd.Flags().Float64("limit", 1000000, "赔偿责任限额 (责任险)")
	policyCreateCmd.Flags().Float64("aggregate", 5000000, "累计赔偿限额 (责任险)")
	policyCreateCmd.Flags().Float64("deductible", 0, "免赔额 (责任险)")

	policyCreateCmd.Flags().String("credit-subject", "", "授信主体 (信用险)")
	policyCreateCmd.Flags().String("guarantee-type", "", "担保方式 (信用/保证险)")
	policyCreateCmd.Flags().String("guarantor", "", "保证人 (保证险)")

	policyUpdateCmd.Flags().String("agent", "", "业务员")
	policyUpdateCmd.Flags().String("remarks", "", "备注")

	policyEndorseCmd.Flags().String("reason", "", "批改原因")
	policyEndorseCmd.Flags().String("by", "system", "批改人")
	policyEndorseCmd.Flags().String("effective-date", "", "生效日期")
	policyEndorseCmd.Flags().String("fields", "", "变更字段，格式: key1=val1,key2=val2")

	policyEndorseApproveCmd.Flags().String("by", "underwriter", "核保人")

	policyRenewCmd.Flags().String("start-date", "", "新保单生效日期")
	policyRenewCmd.Flags().String("agent", "", "新业务员")

	policySurrenderCmd.Flags().String("date", "", "退保日期")
}

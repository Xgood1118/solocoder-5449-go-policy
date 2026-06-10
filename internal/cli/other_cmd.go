package cli

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"policycli/internal/htmlparse"
	"policycli/internal/models"
)

var importCmd = &cobra.Command{
	Use:   "import [file]",
	Short: "从 JSON 文件批量导入保单",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filePath := args[0]
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("读取文件失败: %v\n", err)
			return
		}

		var policies []*models.Policy
		if err := json.Unmarshal(data, &policies); err != nil {
			fmt.Printf("解析 JSON 失败: %v\n", err)
			return
		}

		success := 0
		failed := 0
		for _, p := range policies {
			if err := policyService.Create(p); err != nil {
				fmt.Printf("导入失败 [%s]: %v\n", p.PolicyNo, err)
				failed++
			} else {
				success++
			}
		}

		fmt.Printf("导入完成: 成功 %d 条, 失败 %d 条\n", success, failed)
	},
}

type ReinsurancePolicy struct {
	XMLName        xml.Name `xml:"policy"`
	PolicyNo       string   `xml:"policy_no"`
	PolicyType     string   `xml:"policy_type"`
	Policyholder   string   `xml:"policyholder"`
	Premium        float64  `xml:"premium"`
	SumInsured     float64  `xml:"sum_insured"`
	StartDate      string   `xml:"start_date"`
	EndDate        string   `xml:"end_date"`
	Agent          string   `xml:"agent"`
}

type ReinsuranceExport struct {
	XMLName  xml.Name             `xml:"reinsurance_data"`
	Version  string               `xml:"version,attr"`
	Exported string               `xml:"exported_at,attr"`
	Policies []ReinsurancePolicy  `xml:"policies>policy"`
}

var exportCmd = &cobra.Command{
	Use:   "export [output-file]",
	Short: "导出保单为 XML 格式（再保对接）",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		pType, _ := cmd.Flags().GetString("type")

		policies, err := policyService.List(pType, "", "", "")
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		exportData := ReinsuranceExport{
			Version:  "1.0",
			Exported: "",
		}

		for _, p := range policies {
			sumInsured := 0.0
			switch p.Type {
			case models.PolicyTypeProperty:
				if p.PropertyDetail != nil {
					sumInsured = p.PropertyDetail.InsuranceAmount
				}
			case models.PolicyTypeLife:
				if p.LifeDetail != nil {
					sumInsured = p.LifeDetail.SumInsured
				}
			case models.PolicyTypeLiability:
				if p.LiabilityDetail != nil {
					sumInsured = p.LiabilityDetail.LiabilityLimit
				}
			}

			exportData.Policies = append(exportData.Policies, ReinsurancePolicy{
				PolicyNo:     p.PolicyNo,
				PolicyType:   string(p.Type),
				Policyholder: p.Policyholder,
				Premium:      p.TotalPremium,
				SumInsured:   sumInsured,
				StartDate:    p.StartDate.Format("2006-01-02"),
				EndDate:      p.EndDate.Format("2006-01-02"),
				Agent:        p.Agent,
			})
		}

		output, err := xml.MarshalIndent(exportData, "", "  ")
		if err != nil {
			fmt.Printf("生成 XML 失败: %v\n", err)
			return
		}

		xmlContent := xml.Header + string(output)

		if len(args) > 0 {
			outPath := args[0]
			if err := os.WriteFile(outPath, []byte(xmlContent), 0644); err != nil {
				fmt.Printf("写入文件失败: %v\n", err)
				return
			}
			fmt.Printf("成功导出 %d 条保单到 %s\n", len(policies), outPath)
		} else {
			fmt.Println(xmlContent)
		}
	},
}

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "业务员业绩报表",
	Run: func(cmd *cobra.Command, args []string) {
		agent, _ := cmd.Flags().GetString("agent")

		if agent != "" {
			report, err := policyService.AgentReport(agent)
			if err != nil {
				fmt.Printf("生成报表失败: %v\n", err)
				return
			}

			fmt.Printf("=== 业务员业绩报表 ===\n")
			fmt.Printf("业务员: %s\n", report["agent"])
			fmt.Printf("保单总数: %d\n", report["total_policies"])
			fmt.Printf("总保费: %.2f\n", report["total_premium"])
			fmt.Printf("\n按类型分布:\n")
			byType := report["by_type"].(map[string]int)
			for t, c := range byType {
				fmt.Printf("  %s: %d\n", t, c)
			}
			fmt.Printf("\n按状态分布:\n")
			byStatus := report["by_status"].(map[string]int)
			for s, c := range byStatus {
				fmt.Printf("  %s: %d\n", s, c)
			}
		} else {
			policies, err := policyService.List("", "", "", "")
			if err != nil {
				fmt.Printf("查询失败: %v\n", err)
				return
			}

			agentStats := make(map[string]struct {
				count   int
				premium float64
			})

			for _, p := range policies {
				stats := agentStats[p.Agent]
				stats.count++
				stats.premium += p.TotalPremium
				agentStats[p.Agent] = stats
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"业务员", "保单数", "总保费", "平均保费"})

			for agent, stats := range agentStats {
				avg := 0.0
				if stats.count > 0 {
					avg = stats.premium / float64(stats.count)
				}
				table.Append([]string{
					agent,
					fmt.Sprintf("%d", stats.count),
					fmt.Sprintf("%.2f", stats.premium),
					fmt.Sprintf("%.2f", avg),
				})
			}

			table.Render()
		}
	},
}

var claimCmd = &cobra.Command{
	Use:   "claim",
	Short: "理赔管理",
}

var claimListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出理赔案件",
	Run: func(cmd *cobra.Command, args []string) {
		status, _ := cmd.Flags().GetString("status")
		policyNo, _ := cmd.Flags().GetString("policy")

		claims, err := claimService.List(status, policyNo)
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"理赔号", "保单号", "出险日期", "报案日期", "索赔金额", "已付金额", "状态"})

		for _, c := range claims {
			table.Append([]string{
				c.ClaimNo,
				c.PolicyNo,
				c.AccidentDate.Format("2006-01-02"),
				c.ReportedDate.Format("2006-01-02"),
				fmt.Sprintf("%.2f", c.ClaimAmount),
				fmt.Sprintf("%.2f", c.PaidAmount),
				c.Status,
			})
		}

		table.Render()
		fmt.Printf("共 %d 条理赔记录\n", len(claims))
	},
}

var claimCreateCmd = &cobra.Command{
	Use:   "create [policy-no]",
	Short: "登记理赔案件",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		policyNo := args[0]
		amount, _ := cmd.Flags().GetFloat64("amount")
		desc, _ := cmd.Flags().GetString("desc")
		claimant, _ := cmd.Flags().GetString("claimant")
		phone, _ := cmd.Flags().GetString("phone")

		c := &models.Claim{
			PolicyNo:     policyNo,
			ClaimAmount:  amount,
			AccidentDesc: desc,
			Claimant:     claimant,
			ClaimantPhone: phone,
		}

		if err := claimService.Create(c); err != nil {
			fmt.Printf("登记失败: %v\n", err)
			return
		}

		fmt.Printf("理赔登记成功! 理赔号: %s\n", c.ClaimNo)
	},
}

var httpCmd = &cobra.Command{
	Use:   "http",
	Short: "启动 HTTP API 服务",
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetInt("port")
		fmt.Printf("启动 HTTP API 服务，端口: %d\n", port)
		if err := StartHTTPServer(port); err != nil {
			fmt.Printf("HTTP 服务启动失败: %v\n", err)
		}
	},
}

var fetchCmd = &cobra.Command{
	Use:   "fetch [url]",
	Short: "抓取并解析 HTML 表格（监管公告/同业费率）",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		selector, _ := cmd.Flags().GetString("selector")

		table, err := htmlparse.FetchAndParse(url, selector)
		if err != nil {
			fmt.Printf("抓取失败: %v\n", err)
			return
		}

		fmt.Println(htmlparse.RenderTable(table))
		fmt.Printf("\n共 %d 行数据\n", len(table.Rows))
	},
}

func init() {
	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(claimCmd)
	rootCmd.AddCommand(httpCmd)
	rootCmd.AddCommand(fetchCmd)

	claimCmd.AddCommand(claimListCmd)
	claimCmd.AddCommand(claimCreateCmd)

	exportCmd.Flags().String("type", "", "按保单类型筛选")
	reportCmd.Flags().String("agent", "", "指定业务员")
	claimListCmd.Flags().String("status", "", "按状态筛选")
	claimListCmd.Flags().String("policy", "", "按保单号筛选")

	claimCreateCmd.Flags().Float64("amount", 0, "索赔金额")
	claimCreateCmd.Flags().String("desc", "", "事故描述")
	claimCreateCmd.Flags().String("claimant", "", "索赔人")
	claimCreateCmd.Flags().String("phone", "", "联系电话")

	httpCmd.Flags().Int("port", 9090, "HTTP 服务端口")
	fetchCmd.Flags().String("selector", "table", "CSS 选择器，默认 table")
}

func GetJSONDataDir() string {
	return cfg.JSONDataDir
}

func GetArchiveDir() string {
	return cfg.ArchiveDir
}

func filepathJoin(elem ...string) string {
	return filepath.Join(elem...)
}

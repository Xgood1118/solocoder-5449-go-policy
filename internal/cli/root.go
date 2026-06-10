package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"policycli/internal/claim"
	"policycli/internal/config"
	"policycli/internal/endorse"
	"policycli/internal/pdfdoc"
	"policycli/internal/policy"
	"policycli/internal/renew"
	"policycli/internal/storage"
)

var (
	store         *storage.Store
	policyService *policy.Service
	endorseService *endorse.Service
	claimService   *claim.Service
	renewService   *renew.Service
	pdfGen         *pdfdoc.Generator
	cfg            *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "policycli",
	Short: "保险保单管理命令行工具",
	Long:  `一个用于管理保险保单的命令行工具，支持保单CRUD、批改、续保、理赔、报表等功能。`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initServices)
}

func initServices() {
	cfg = config.Load()

	var err error
	store, err = storage.NewStore(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化存储失败: %v\n", err)
		os.Exit(1)
	}

	policyService = policy.NewService(store)
	endorseService = endorse.NewService(store, policyService)
	claimService = claim.NewService(store, endorseService)
	renewService = renew.NewService(store, policyService)
	pdfGen = pdfdoc.NewGenerator(cfg)
}

func GetStore() *storage.Store {
	return store
}

func GetPolicyService() *policy.Service {
	return policyService
}

func GetEndorseService() *endorse.Service {
	return endorseService
}

func GetClaimService() *claim.Service {
	return claimService
}

func GetRenewService() *renew.Service {
	return renewService
}

func GetPDFGenerator() *pdfdoc.Generator {
	return pdfGen
}

func GetConfig() *config.Config {
	return cfg
}

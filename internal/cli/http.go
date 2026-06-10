package cli

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"policycli/internal/models"
)

func StartHTTPServer(port int) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	api := r.Group("/api/v1")

	api.GET("/policies", listPoliciesHandler)
	api.GET("/policies/:id", getPolicyHandler)
	api.POST("/policies", createPolicyHandler)
	api.PUT("/policies/:id", updatePolicyHandler)
	api.POST("/policies/:id/endorse", endorsePolicyHandler)
	api.POST("/policies/:id/renew", renewPolicyHandler)
	api.POST("/policies/:id/status", changeStatusHandler)
	api.POST("/policies/:id/surrender", surrenderPolicyHandler)
	api.POST("/policies/:id/lost", reportLostHandler)
	api.POST("/policies/:id/unlost", unreportLostHandler)

	api.GET("/endorsements/pending", pendingEndorsementsHandler)
	api.POST("/endorsements/:id/approve", approveEndorsementHandler)

	api.GET("/claims", listClaimsHandler)
	api.POST("/claims", createClaimHandler)

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("HTTP API 服务运行在 http://localhost:%d\n", port)
	return r.Run(addr)
}

func listPoliciesHandler(c *gin.Context) {
	pType := c.Query("type")
	status := c.Query("status")
	agent := c.Query("agent")
	keyword := c.Query("keyword")

	policies, err := policyService.List(pType, status, agent, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  policies,
		"total": len(policies),
	})
}

func getPolicyHandler(c *gin.Context) {
	policyNo := c.Param("id")

	p, err := policyService.Get(policyNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

func createPolicyHandler(c *gin.Context) {
	var p models.Policy
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := policyService.Create(&p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

func updatePolicyHandler(c *gin.Context) {
	policyNo := c.Param("id")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := policyService.Get(policyNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if agent, ok := updates["agent"].(string); ok && agent != "" {
		p.Agent = agent
	}
	if remarks, ok := updates["remarks"].(string); ok {
		p.Remarks = remarks
	}

	if err := policyService.Update(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

type endorseRequest struct {
	Fields   map[string]interface{} `json:"fields"`
	Reason   string                 `json:"reason"`
	By       string                 `json:"by"`
	Date     string                 `json:"effective_date"`
}

func endorsePolicyHandler(c *gin.Context) {
	policyNo := c.Param("id")

	var req endorseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	effDate := time.Now()
	if req.Date != "" {
		if t, err := time.Parse("2006-01-02", req.Date); err == nil {
			effDate = t
		}
	}

	e, err := endorseService.CreateEndorsement(policyNo, req.Fields, req.Reason, req.By, effDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, e)
}

type renewRequest struct {
	StartDate string                 `json:"start_date"`
	Updates   map[string]interface{} `json:"updates"`
}

func renewPolicyHandler(c *gin.Context) {
	policyNo := c.Param("id")

	var req renewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate := time.Now()
	if req.StartDate != "" {
		if t, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			startDate = t
		}
	}

	newPolicy, err := renewService.RenewPolicy(policyNo, startDate, req.Updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, newPolicy)
}

type statusRequest struct {
	Status string `json:"status"`
}

func changeStatusHandler(c *gin.Context) {
	policyNo := c.Param("id")

	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := policyService.ChangeStatus(policyNo, models.PolicyStatus(req.Status)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "status updated"})
}

func surrenderPolicyHandler(c *gin.Context) {
	policyNo := c.Param("id")
	dateStr := c.Query("date")

	surrenderDate := time.Now()
	if dateStr != "" {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			surrenderDate = t
		}
	}

	result, err := policyService.Surrender(policyNo, surrenderDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func reportLostHandler(c *gin.Context) {
	policyNo := c.Param("id")

	if err := policyService.ReportLost(policyNo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "policy reported as lost"})
}

func unreportLostHandler(c *gin.Context) {
	policyNo := c.Param("id")

	if err := policyService.UnreportLost(policyNo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "policy unreported as lost"})
}

func pendingEndorsementsHandler(c *gin.Context) {
	list, err := endorseService.ListPending()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  list,
		"total": len(list),
	})
}

func approveEndorsementHandler(c *gin.Context) {
	endorseID := c.Param("id")
	by := c.DefaultQuery("by", "api_user")

	e, err := endorseService.ApproveEndorsement(endorseID, by)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, e)
}

func listClaimsHandler(c *gin.Context) {
	status := c.Query("status")
	policyNo := c.Query("policy")

	claims, err := claimService.List(status, policyNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  claims,
		"total": len(claims),
	})
}

func createClaimHandler(c *gin.Context) {
	var claim models.Claim
	if err := c.ShouldBindJSON(&claim); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := claimService.Create(&claim); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, claim)
}

func parseInt(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

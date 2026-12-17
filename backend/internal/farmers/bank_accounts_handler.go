package farmers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/auth"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

type bankAccountDTO struct {
	ID                  string  `json:"id"`
	CompanyFarmerID     string  `json:"company_farmer_id"`
	BankName            string  `json:"bank_name"`
	BankCode            *string `json:"bank_code"`
	AccountName         string  `json:"account_name"`
	AccountNumberMasked string  `json:"account_number_masked"`
	BranchName          *string `json:"branch_name"`
	VerificationStatus  string  `json:"verification_status"`
	IsPrimary           bool    `json:"is_primary"`
	VerifiedAt          *string `json:"verified_at"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
}

func toBankAccountDTO(v BankAccountView) bankAccountDTO {
	var verifiedAt *string
	if v.VerifiedAt != nil {
		s := v.VerifiedAt.UTC().Format(time.RFC3339)
		verifiedAt = &s
	}
	return bankAccountDTO{
		ID:                  v.ID,
		CompanyFarmerID:     v.CompanyFarmerID,
		BankName:            v.BankName,
		BankCode:            v.BankCode,
		AccountName:         v.AccountName,
		AccountNumberMasked: v.AccountNumberMasked,
		BranchName:          v.BranchName,
		VerificationStatus:  v.VerificationStatus,
		IsPrimary:           v.IsPrimary,
		VerifiedAt:          verifiedAt,
		CreatedAt:           v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:           v.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *Handler) listBankAccounts(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	items, err := h.svc.ListBankAccounts(c.Request.Context(), p.CompanyID, c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]bankAccountDTO, 0, len(items))
	for _, item := range items {
		data = append(data, toBankAccountDTO(item))
	}
	httpx.OK(c, http.StatusOK, "", data)
}

type addBankAccountRequest struct {
	BankName      string `json:"bank_name"`
	BankCode      string `json:"bank_code"`
	AccountName   string `json:"account_name"`
	AccountNumber string `json:"account_number"`
	BranchName    string `json:"branch_name"`
	IsPrimary     bool   `json:"is_primary"`
}

func (h *Handler) addBankAccount(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req addBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	view, err := h.svc.AddBankAccount(c.Request.Context(), AddBankAccountInput{
		CompanyID:     p.CompanyID,
		ActorID:       p.UserID,
		RequestID:     httpx.RequestID(c),
		FarmerID:      c.Param("id"),
		BankName:      req.BankName,
		BankCode:      req.BankCode,
		AccountName:   req.AccountName,
		AccountNumber: req.AccountNumber,
		BranchName:    req.BranchName,
		IsPrimary:     req.IsPrimary,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Bank account added.", toBankAccountDTO(view))
}

type updateBankAccountRequest struct {
	BankName      *string `json:"bank_name"`
	BankCode      *string `json:"bank_code"`
	AccountName   *string `json:"account_name"`
	AccountNumber *string `json:"account_number"`
	BranchName    *string `json:"branch_name"`
	Reason        string  `json:"reason"`
}

func (h *Handler) updateBankAccount(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req updateBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	view, err := h.svc.UpdateBankAccount(c.Request.Context(), UpdateBankAccountInput{
		CompanyID:     p.CompanyID,
		ActorID:       p.UserID,
		RequestID:     httpx.RequestID(c),
		FarmerID:      c.Param("id"),
		AccountID:     c.Param("accountId"),
		BankName:      req.BankName,
		BankCode:      req.BankCode,
		AccountName:   req.AccountName,
		AccountNumber: req.AccountNumber,
		BranchName:    req.BranchName,
		Reason:        req.Reason,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Bank account updated.", toBankAccountDTO(view))
}

func (h *Handler) verifyBankAccount(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	view, err := h.svc.VerifyBankAccount(c.Request.Context(), p.CompanyID, p.UserID, httpx.RequestID(c), c.Param("id"), c.Param("accountId"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Bank account verified.", toBankAccountDTO(view))
}

func (h *Handler) setPrimaryBankAccount(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	view, err := h.svc.SetPrimaryBankAccount(c.Request.Context(), p.CompanyID, p.UserID, httpx.RequestID(c), c.Param("id"), c.Param("accountId"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Primary bank account updated.", toBankAccountDTO(view))
}

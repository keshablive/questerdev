package controllers

import (
	"quester/internal/modules/lms/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CertificateController handles certificate HTTP requests
type CertificateController struct {
	certificateService *services.CertificateService
}

// NewCertificateController creates a new certificate controller
func NewCertificateController(certificateService *services.CertificateService) *CertificateController {
	return &CertificateController{certificateService: certificateService}
}

// GetMyCertificates returns user's certificates
func (ctrl *CertificateController) GetMyCertificates(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	certs, err := ctrl.certificateService.GetByUser(c.Context(), tenant.TenantID, tenant.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, certs)
}

// GetByID returns a certificate by ID (public)
func (ctrl *CertificateController) GetByID(c *fiber.Ctx) error {
	certID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid certificate ID")
	}

	cert, err := ctrl.certificateService.GetByID(c.Context(), certID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, cert)
}

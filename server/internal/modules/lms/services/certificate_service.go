package services

import (
	"context"
	"fmt"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// CertificateService handles certificate business logic
type CertificateService struct {
	certificateRepo CertificateRepository
	courseRepo      CourseRepository
	tm              database.TransactionManager
}

// NewCertificateService creates a new certificate service
func NewCertificateService(
	certificateRepo CertificateRepository,
	courseRepo CourseRepository,
	tm database.TransactionManager,
) *CertificateService {
	return &CertificateService{
		certificateRepo: certificateRepo,
		courseRepo:      courseRepo,
		tm:              tm,
	}
}

// Issue issues a certificate for course completion
func (s *CertificateService) Issue(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*CertificateResponse, error) {
	// Check if already issued
	exists, err := s.certificateRepo.Exists(ctx, tenantID, userID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to check certificate: %w", err)
	}
	if exists {
		cert, _ := s.certificateRepo.FindByUserAndCourse(ctx, tenantID, userID, courseID)
		if cert != nil {
			resp := ToCertificateResponse(cert)
			return &resp, nil
		}
	}

	// Get course for title
	course, err := s.courseRepo.FindByID(ctx, tenantID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	// Generate certificate URL
	certID := uuid.New()
	certURL := fmt.Sprintf("/api/v1/certificates/%s", certID.String())

	certificate := &models.Certificate{
		ID:       certID,
		TenantID: tenantID,
		UserID:   userID,
		CourseID: courseID,
		CertURL:  certURL,
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.certificateRepo.Create(ctx, certificate); err != nil {
			return fmt.Errorf("failed to create certificate: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := ToCertificateResponse(certificate)
	resp.CourseTitle = course.Title

	// TODO: Generate PDF asynchronously
	// go s.generatePDF(certificate)

	return &resp, nil
}

// GetByUser returns user's certificates
func (s *CertificateService) GetByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]CertificateResponse, error) {
	certs, err := s.certificateRepo.FindByUser(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get certificates: %w", err)
	}

	responses := ToCertificateResponses(certs)

	// Enrich with course titles
	for i, cert := range certs {
		course, _ := s.courseRepo.FindByID(ctx, tenantID, cert.CourseID)
		if course != nil {
			responses[i].CourseTitle = course.Title
		}
	}

	return responses, nil
}

// GetByID returns a certificate by ID (public access)
func (s *CertificateService) GetByID(ctx context.Context, certificateID uuid.UUID) (*CertificateResponse, error) {
	cert, err := s.certificateRepo.FindByID(ctx, certificateID)
	if err != nil {
		return nil, models.ErrCertificateNotFound
	}

	resp := ToCertificateResponse(cert)

	// Get course title
	course, _ := s.courseRepo.FindByID(ctx, cert.TenantID, cert.CourseID)
	if course != nil {
		resp.CourseTitle = course.Title
	}

	return &resp, nil
}

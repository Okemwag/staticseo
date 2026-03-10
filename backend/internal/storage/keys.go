package storage

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// GeneratePDFKey generates a storage key for a PDF report
func GeneratePDFKey(orgID, runID uuid.UUID) string {
	return fmt.Sprintf("reports/%s/%s/%s.pdf", orgID, runID, time.Now().Format("20060102"))
}

// GenerateLighthouseKey generates a storage key for Lighthouse JSON
func GenerateLighthouseKey(orgID, runID uuid.UUID, urlHash string) string {
	return fmt.Sprintf("lighthouse/%s/%s/%s.json", orgID, runID, urlHash)
}

// GenerateScreenshotKey generates a storage key for a screenshot
func GenerateScreenshotKey(orgID, runID uuid.UUID, urlHash string) string {
	return fmt.Sprintf("screenshots/%s/%s/%s.png", orgID, runID, urlHash)
}

package reports

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

// PDFGenerator generates PDFs from HTML
type PDFGenerator struct {
	logger *zap.Logger
}

// NewPDFGenerator creates a new PDF generator
func NewPDFGenerator(logger *zap.Logger) *PDFGenerator {
	return &PDFGenerator{
		logger: logger,
	}
}

// GeneratePDF converts HTML to PDF using headless Chrome
func (p *PDFGenerator) GeneratePDF(ctx context.Context, htmlContent []byte) ([]byte, error) {
	// Create temp HTML file URL
	htmlURL := fmt.Sprintf("data:text/html;base64,%s", base64.StdEncoding.EncodeToString(htmlContent))

	// Create Chrome context
	allocCtx, cancel := chromedp.NewContext(ctx)
	defer cancel()

	var pdfBuffer []byte

	// Generate PDF
	if err := chromedp.Run(allocCtx,
		chromedp.Navigate(htmlURL),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			pdfBuffer, _, err = page.PrintToPDF().Do(ctx)
			return err
		}),
	); err != nil {
		return nil, err
	}

	return pdfBuffer, nil
}

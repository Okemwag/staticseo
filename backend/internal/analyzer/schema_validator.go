package analyzer

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SchemaValidationResult contains schema.org validation data
type SchemaValidationResult struct {
	URL            string
	JSONLDBlocks   []JSONLDBlock
	TotalSchemas   int
	ValidSchemas   int
	InvalidSchemas int
	Issues         []SchemaIssue
}

// JSONLDBlock represents a single JSON-LD block
type JSONLDBlock struct {
	Raw        string
	Type       string
	Types      []string // For @graph with multiple types
	Valid      bool
	Errors     []string
	Warnings   []string
	Properties map[string]interface{}
}

// SchemaIssue represents a schema validation issue
type SchemaIssue struct {
	Type       string // "error", "warning"
	Code       string
	Message    string
	Path       string
	SchemaType string
}

// SchemaValidator validates Schema.org JSON-LD markup
type SchemaValidator struct {
	requiredProps    map[string][]string
	recommendedProps map[string][]string
}

// NewSchemaValidator creates a new schema validator
func NewSchemaValidator() *SchemaValidator {
	return &SchemaValidator{
		requiredProps: map[string][]string{
			"Article":         {"headline", "author", "datePublished"},
			"NewsArticle":     {"headline", "author", "datePublished"},
			"BlogPosting":     {"headline", "author", "datePublished"},
			"Product":         {"name"},
			"LocalBusiness":   {"name", "address"},
			"Organization":    {"name"},
			"Person":          {"name"},
			"Event":           {"name", "startDate", "location"},
			"Recipe":          {"name", "recipeIngredient"},
			"FAQPage":         {"mainEntity"},
			"HowTo":           {"name", "step"},
			"BreadcrumbList":  {"itemListElement"},
			"WebPage":         {"name"},
			"WebSite":         {"name"},
			"VideoObject":     {"name", "uploadDate"},
			"ImageObject":     {"contentUrl"},
			"Review":          {"reviewRating", "author"},
			"AggregateRating": {"ratingValue", "reviewCount"},
			"Offer":           {"price", "priceCurrency"},
			"ItemList":        {"itemListElement"},
			"SearchAction":    {"target", "query-input"},
		},
		recommendedProps: map[string][]string{
			"Article":        {"image", "publisher", "dateModified", "description"},
			"Product":        {"image", "description", "offers", "aggregateRating", "brand"},
			"LocalBusiness":  {"telephone", "openingHours", "geo", "image"},
			"Organization":   {"logo", "url", "contactPoint"},
			"Event":          {"description", "image", "offers", "performer"},
			"Recipe":         {"image", "description", "prepTime", "cookTime", "nutrition"},
			"FAQPage":        {},
			"BreadcrumbList": {},
			"VideoObject":    {"description", "thumbnailUrl", "duration"},
		},
	}
}

// ValidateJSONLD validates JSON-LD content
func (sv *SchemaValidator) ValidateJSONLD(jsonContent string) *JSONLDBlock {
	block := &JSONLDBlock{
		Raw:        jsonContent,
		Valid:      true,
		Errors:     []string{},
		Warnings:   []string{},
		Properties: make(map[string]interface{}),
	}

	// Parse JSON
	var data interface{}
	if err := json.Unmarshal([]byte(jsonContent), &data); err != nil {
		block.Valid = false
		block.Errors = append(block.Errors, fmt.Sprintf("Invalid JSON: %s", err.Error()))
		return block
	}

	// Handle different structures
	switch v := data.(type) {
	case map[string]interface{}:
		sv.validateObject(v, block, "")
	case []interface{}:
		// Array of schemas
		for i, item := range v {
			if obj, ok := item.(map[string]interface{}); ok {
				sv.validateObject(obj, block, fmt.Sprintf("[%d]", i))
			}
		}
	default:
		block.Valid = false
		block.Errors = append(block.Errors, "JSON-LD must be an object or array")
	}

	return block
}

func (sv *SchemaValidator) validateObject(obj map[string]interface{}, block *JSONLDBlock, path string) {
	block.Properties = obj

	// Check for @graph (multiple entities)
	if graph, ok := obj["@graph"]; ok {
		if graphArray, ok := graph.([]interface{}); ok {
			for i, item := range graphArray {
				if graphObj, ok := item.(map[string]interface{}); ok {
					sv.validateSingleEntity(graphObj, block, fmt.Sprintf("@graph[%d]", i))
				}
			}
		}
		return
	}

	// Single entity
	sv.validateSingleEntity(obj, block, path)
}

func (sv *SchemaValidator) validateSingleEntity(obj map[string]interface{}, block *JSONLDBlock, path string) {
	// Get @type
	schemaType := ""
	if t, ok := obj["@type"]; ok {
		switch v := t.(type) {
		case string:
			schemaType = v
		case []interface{}:
			if len(v) > 0 {
				if s, ok := v[0].(string); ok {
					schemaType = s
				}
			}
		}
	}

	if schemaType == "" {
		block.Errors = append(block.Errors, fmt.Sprintf("%s: Missing @type property", path))
		block.Valid = false
		return
	}

	// Normalize type (remove schema.org prefix)
	schemaType = strings.TrimPrefix(schemaType, "http://schema.org/")
	schemaType = strings.TrimPrefix(schemaType, "https://schema.org/")

	if block.Type == "" {
		block.Type = schemaType
	}
	block.Types = append(block.Types, schemaType)

	// Check required properties
	if required, ok := sv.requiredProps[schemaType]; ok {
		for _, prop := range required {
			if _, exists := obj[prop]; !exists {
				block.Errors = append(block.Errors,
					fmt.Sprintf("%s (%s): Missing required property '%s'", path, schemaType, prop))
				block.Valid = false
			}
		}
	}

	// Check recommended properties
	if recommended, ok := sv.recommendedProps[schemaType]; ok {
		for _, prop := range recommended {
			if _, exists := obj[prop]; !exists {
				block.Warnings = append(block.Warnings,
					fmt.Sprintf("%s (%s): Missing recommended property '%s'", path, schemaType, prop))
			}
		}
	}

	// Validate specific types
	sv.validateTypeSpecific(obj, schemaType, block, path)
}

func (sv *SchemaValidator) validateTypeSpecific(obj map[string]interface{}, schemaType string, block *JSONLDBlock, path string) {
	switch schemaType {
	case "Product":
		sv.validateProduct(obj, block, path)
	case "LocalBusiness", "Restaurant", "Store":
		sv.validateLocalBusiness(obj, block, path)
	case "Article", "NewsArticle", "BlogPosting":
		sv.validateArticle(obj, block, path)
	case "BreadcrumbList":
		sv.validateBreadcrumb(obj, block, path)
	case "FAQPage":
		sv.validateFAQ(obj, block, path)
	case "Review", "AggregateRating":
		sv.validateRating(obj, block, path)
	}
}

func (sv *SchemaValidator) validateProduct(obj map[string]interface{}, block *JSONLDBlock, path string) {
	// Check for offers
	if offers, ok := obj["offers"]; ok {
		switch v := offers.(type) {
		case map[string]interface{}:
			sv.validateOffer(v, block, path+".offers")
		case []interface{}:
			for i, offer := range v {
				if offerObj, ok := offer.(map[string]interface{}); ok {
					sv.validateOffer(offerObj, block, fmt.Sprintf("%s.offers[%d]", path, i))
				}
			}
		}
	}
}

func (sv *SchemaValidator) validateOffer(obj map[string]interface{}, block *JSONLDBlock, path string) {
	// Check price
	if price, ok := obj["price"]; ok {
		if _, isNum := price.(float64); !isNum {
			if priceStr, isStr := price.(string); isStr && priceStr == "" {
				block.Errors = append(block.Errors, fmt.Sprintf("%s: Price cannot be empty", path))
				block.Valid = false
			}
		}
	}

	// Check availability
	if availability, ok := obj["availability"]; ok {
		validAvailability := []string{
			"InStock", "OutOfStock", "PreOrder", "BackOrder",
			"Discontinued", "InStoreOnly", "LimitedAvailability",
			"OnlineOnly", "SoldOut",
		}
		if avStr, ok := availability.(string); ok {
			avStr = strings.TrimPrefix(avStr, "http://schema.org/")
			avStr = strings.TrimPrefix(avStr, "https://schema.org/")
			valid := false
			for _, v := range validAvailability {
				if avStr == v {
					valid = true
					break
				}
			}
			if !valid {
				block.Warnings = append(block.Warnings,
					fmt.Sprintf("%s: Unknown availability value '%s'", path, avStr))
			}
		}
	}
}

func (sv *SchemaValidator) validateLocalBusiness(obj map[string]interface{}, block *JSONLDBlock, path string) {
	// Check address structure
	if address, ok := obj["address"]; ok {
		if addrObj, ok := address.(map[string]interface{}); ok {
			requiredAddr := []string{"streetAddress", "addressLocality", "addressCountry"}
			for _, prop := range requiredAddr {
				if _, exists := addrObj[prop]; !exists {
					block.Warnings = append(block.Warnings,
						fmt.Sprintf("%s.address: Missing recommended property '%s'", path, prop))
				}
			}
		}
	}
}

func (sv *SchemaValidator) validateArticle(obj map[string]interface{}, block *JSONLDBlock, path string) {
	// Check date format
	if datePublished, ok := obj["datePublished"]; ok {
		if dateStr, ok := datePublished.(string); ok {
			if !isValidISO8601(dateStr) {
				block.Warnings = append(block.Warnings,
					fmt.Sprintf("%s: datePublished should be in ISO 8601 format", path))
			}
		}
	}
}

func (sv *SchemaValidator) validateBreadcrumb(obj map[string]interface{}, block *JSONLDBlock, path string) {
	if items, ok := obj["itemListElement"]; ok {
		if itemArray, ok := items.([]interface{}); ok {
			for i, item := range itemArray {
				if itemObj, ok := item.(map[string]interface{}); ok {
					if _, hasPos := itemObj["position"]; !hasPos {
						block.Errors = append(block.Errors,
							fmt.Sprintf("%s.itemListElement[%d]: Missing required 'position'", path, i))
						block.Valid = false
					}
					if _, hasItem := itemObj["item"]; !hasItem {
						if _, hasName := itemObj["name"]; !hasName {
							block.Errors = append(block.Errors,
								fmt.Sprintf("%s.itemListElement[%d]: Must have 'item' or 'name'", path, i))
							block.Valid = false
						}
					}
				}
			}
		}
	}
}

func (sv *SchemaValidator) validateFAQ(obj map[string]interface{}, block *JSONLDBlock, path string) {
	if mainEntity, ok := obj["mainEntity"]; ok {
		if qaArray, ok := mainEntity.([]interface{}); ok {
			for i, qa := range qaArray {
				if qaObj, ok := qa.(map[string]interface{}); ok {
					if _, hasName := qaObj["name"]; !hasName {
						block.Errors = append(block.Errors,
							fmt.Sprintf("%s.mainEntity[%d]: Missing 'name' (question)", path, i))
						block.Valid = false
					}
					if _, hasAnswer := qaObj["acceptedAnswer"]; !hasAnswer {
						block.Errors = append(block.Errors,
							fmt.Sprintf("%s.mainEntity[%d]: Missing 'acceptedAnswer'", path, i))
						block.Valid = false
					}
				}
			}
		}
	}
}

func (sv *SchemaValidator) validateRating(obj map[string]interface{}, block *JSONLDBlock, path string) {
	if ratingValue, ok := obj["ratingValue"]; ok {
		if rv, isNum := ratingValue.(float64); isNum {
			if rv < 0 || rv > 5 {
				block.Warnings = append(block.Warnings,
					fmt.Sprintf("%s: ratingValue %.1f outside typical 0-5 range", path, rv))
			}
		}
	}

	if bestRating, ok := obj["bestRating"]; ok {
		if br, isNum := bestRating.(float64); isNum {
			if br != 5 {
				// Non-standard best rating, should have both best and worst
				if _, hasWorst := obj["worstRating"]; !hasWorst {
					block.Warnings = append(block.Warnings,
						fmt.Sprintf("%s: Custom bestRating requires worstRating", path))
				}
			}
		}
	}
}

func isValidISO8601(date string) bool {
	// Basic ISO 8601 validation
	if len(date) < 10 {
		return false
	}
	// Check for YYYY-MM-DD format at minimum
	if date[4] != '-' || date[7] != '-' {
		return false
	}
	return true
}

// AnalyzeSchemaOrg generates Schema.org validation findings
func AnalyzeSchemaOrg(results []SchemaValidationResult) []RawFinding {
	var findings []RawFinding

	missingSchema := []string{}
	invalidSchema := []string{}
	warningSchema := []string{}

	for _, result := range results {
		if result.TotalSchemas == 0 {
			missingSchema = append(missingSchema, result.URL)
		}
		if result.InvalidSchemas > 0 {
			invalidSchema = append(invalidSchema, result.URL)
		}
		for _, block := range result.JSONLDBlocks {
			if len(block.Warnings) > 0 {
				warningSchema = append(warningSchema, result.URL)
				break
			}
		}
	}

	if len(invalidSchema) > 0 {
		findings = append(findings, RawFinding{
			Category:      "structured_data",
			Code:          "invalid_schema_org",
			Severity:      "high",
			Title:         "Pages with invalid Schema.org markup",
			Description:   "Invalid structured data will not be processed by search engines and won't generate rich results.",
			Evidence:      map[string]interface{}{"validation": "failed"},
			AffectedCount: len(invalidSchema),
			SampleURLs:    getSampleURLs(invalidSchema, 5),
			ImpactScore:   8,
			EffortScore:   3,
		})
	}

	if len(warningSchema) > 0 && len(warningSchema) != len(invalidSchema) {
		findings = append(findings, RawFinding{
			Category:      "structured_data",
			Code:          "schema_warnings",
			Severity:      "medium",
			Title:         "Pages with Schema.org best practice warnings",
			Description:   "Adding recommended properties can improve rich result eligibility.",
			Evidence:      map[string]interface{}{"validation": "warnings"},
			AffectedCount: len(warningSchema),
			SampleURLs:    getSampleURLs(warningSchema, 5),
			ImpactScore:   5,
			EffortScore:   3,
		})
	}

	return findings
}

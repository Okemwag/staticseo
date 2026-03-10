package analyzer

import (
	"math"
	"regexp"
	"sort"
	"strings"
)

// ContentAnalysisResult contains advanced content metrics
type ContentAnalysisResult struct {
	URL              string
	WordCount        int
	SentenceCount    int
	SyllableCount    int
	ReadabilityScore float64 // Flesch-Kincaid Reading Ease
	GradeLevel       float64 // Flesch-Kincaid Grade Level
	Keywords         []KeywordScore
	LastModified     string // For freshness detection
}

// KeywordScore represents a keyword with its TF-IDF score
type KeywordScore struct {
	Keyword string
	TF      float64 // Term Frequency
	IDF     float64 // Inverse Document Frequency
	TFIDF   float64 // Combined score
	Count   int
}

// TextAnalyzer performs advanced text analysis
type TextAnalyzer struct {
	stopWords    map[string]bool
	documentFreq map[string]int
	totalDocs    int
}

// NewTextAnalyzer creates a new text analyzer with English stop words
func NewTextAnalyzer() *TextAnalyzer {
	stopWords := map[string]bool{
		"a": true, "an": true, "and": true, "are": true, "as": true, "at": true,
		"be": true, "by": true, "for": true, "from": true, "has": true, "he": true,
		"in": true, "is": true, "it": true, "its": true, "of": true, "on": true,
		"or": true, "that": true, "the": true, "to": true, "was": true, "were": true,
		"will": true, "with": true, "this": true, "but": true, "they": true,
		"have": true, "had": true, "what": true, "when": true, "where": true,
		"who": true, "which": true, "why": true, "how": true, "all": true,
		"each": true, "every": true, "both": true, "few": true, "more": true,
		"most": true, "other": true, "some": true, "such": true, "no": true,
		"nor": true, "not": true, "only": true, "own": true, "same": true,
		"so": true, "than": true, "too": true, "very": true, "just": true,
		"can": true, "could": true, "should": true, "would": true, "may": true,
		"might": true, "must": true, "shall": true, "do": true, "does": true,
		"did": true, "doing": true, "been": true, "being": true, "having": true,
		"i": true, "me": true, "my": true, "myself": true, "we": true, "our": true,
		"ours": true, "ourselves": true, "you": true, "your": true, "yours": true,
		"yourself": true, "yourselves": true, "him": true, "his": true, "himself": true,
		"she": true, "her": true, "hers": true, "herself": true, "them": true,
		"their": true, "theirs": true, "themselves": true, "into": true, "through": true,
		"during": true, "before": true, "after": true, "above": true, "below": true,
		"between": true, "under": true, "again": true, "further": true, "then": true,
		"once": true, "here": true, "there": true, "any": true, "about": true,
	}

	return &TextAnalyzer{
		stopWords:    stopWords,
		documentFreq: make(map[string]int),
		totalDocs:    0,
	}
}

// AnalyzeContent performs comprehensive content analysis
func (ta *TextAnalyzer) AnalyzeContent(text string, url string) *ContentAnalysisResult {
	result := &ContentAnalysisResult{
		URL: url,
	}

	// Clean and tokenize
	words := ta.tokenize(text)
	sentences := ta.splitSentences(text)

	result.WordCount = len(words)
	result.SentenceCount = len(sentences)
	result.SyllableCount = ta.countSyllables(words)

	// Calculate readability scores
	result.ReadabilityScore, result.GradeLevel = ta.calculateReadability(
		result.WordCount,
		result.SentenceCount,
		result.SyllableCount,
	)

	// Calculate TF for keywords
	result.Keywords = ta.calculateTF(words)

	return result
}

// BuildCorpus builds IDF scores from multiple documents
func (ta *TextAnalyzer) BuildCorpus(documents []string) {
	ta.documentFreq = make(map[string]int)
	ta.totalDocs = len(documents)

	for _, doc := range documents {
		words := ta.tokenize(doc)
		seen := make(map[string]bool)

		for _, word := range words {
			if !ta.stopWords[word] && len(word) > 2 && !seen[word] {
				ta.documentFreq[word]++
				seen[word] = true
			}
		}
	}
}

// CalculateTFIDF calculates TF-IDF scores for a document
func (ta *TextAnalyzer) CalculateTFIDF(text string) []KeywordScore {
	words := ta.tokenize(text)
	tfScores := ta.calculateTF(words)

	// Add IDF and calculate TF-IDF
	for i := range tfScores {
		df := ta.documentFreq[tfScores[i].Keyword]
		if df > 0 && ta.totalDocs > 0 {
			tfScores[i].IDF = math.Log(float64(ta.totalDocs) / float64(df))
		} else {
			tfScores[i].IDF = 0
		}
		tfScores[i].TFIDF = tfScores[i].TF * tfScores[i].IDF
	}

	// Sort by TF-IDF score descending
	sort.Slice(tfScores, func(i, j int) bool {
		return tfScores[i].TFIDF > tfScores[j].TFIDF
	})

	// Return top 20 keywords
	if len(tfScores) > 20 {
		return tfScores[:20]
	}
	return tfScores
}

func (ta *TextAnalyzer) tokenize(text string) []string {
	// Convert to lowercase and extract words
	text = strings.ToLower(text)
	wordRegex := regexp.MustCompile(`[a-z]+`)
	words := wordRegex.FindAllString(text, -1)

	// Filter stop words and short words
	filtered := make([]string, 0, len(words))
	for _, word := range words {
		if !ta.stopWords[word] && len(word) > 2 {
			filtered = append(filtered, word)
		}
	}
	return filtered
}

func (ta *TextAnalyzer) splitSentences(text string) []string {
	// Split on sentence-ending punctuation
	sentenceRegex := regexp.MustCompile(`[.!?]+`)
	sentences := sentenceRegex.Split(text, -1)

	// Filter empty sentences
	filtered := make([]string, 0, len(sentences))
	for _, s := range sentences {
		s = strings.TrimSpace(s)
		if len(s) > 0 {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

func (ta *TextAnalyzer) countSyllables(words []string) int {
	total := 0
	for _, word := range words {
		total += ta.countWordSyllables(word)
	}
	return total
}

func (ta *TextAnalyzer) countWordSyllables(word string) int {
	word = strings.ToLower(word)
	if len(word) <= 3 {
		return 1
	}

	// Count vowel groups
	vowels := "aeiouy"
	count := 0
	prevIsVowel := false

	for _, char := range word {
		isVowel := strings.ContainsRune(vowels, char)
		if isVowel && !prevIsVowel {
			count++
		}
		prevIsVowel = isVowel
	}

	// Handle silent 'e'
	if strings.HasSuffix(word, "e") && count > 1 {
		count--
	}

	// Handle common suffixes
	if strings.HasSuffix(word, "le") && len(word) > 2 {
		prevChar := word[len(word)-3]
		if !strings.ContainsRune(vowels, rune(prevChar)) {
			count++
		}
	}

	if count == 0 {
		count = 1
	}
	return count
}

func (ta *TextAnalyzer) calculateTF(words []string) []KeywordScore {
	// Count word frequencies
	freq := make(map[string]int)
	for _, word := range words {
		freq[word]++
	}

	// Calculate TF
	totalWords := len(words)
	scores := make([]KeywordScore, 0, len(freq))

	for word, count := range freq {
		tf := float64(count) / float64(totalWords)
		scores = append(scores, KeywordScore{
			Keyword: word,
			TF:      tf,
			Count:   count,
		})
	}

	// Sort by frequency
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Count > scores[j].Count
	})

	return scores
}

// calculateReadability computes Flesch-Kincaid scores
func (ta *TextAnalyzer) calculateReadability(words, sentences, syllables int) (readingEase, gradeLevel float64) {
	if sentences == 0 || words == 0 {
		return 0, 0
	}

	avgSentenceLength := float64(words) / float64(sentences)
	avgSyllablesPerWord := float64(syllables) / float64(words)

	// Flesch Reading Ease: 206.835 - 1.015(words/sentences) - 84.6(syllables/words)
	readingEase = 206.835 - (1.015 * avgSentenceLength) - (84.6 * avgSyllablesPerWord)

	// Flesch-Kincaid Grade Level: 0.39(words/sentences) + 11.8(syllables/words) - 15.59
	gradeLevel = (0.39 * avgSentenceLength) + (11.8 * avgSyllablesPerWord) - 15.59

	// Clamp values
	if readingEase < 0 {
		readingEase = 0
	}
	if readingEase > 100 {
		readingEase = 100
	}
	if gradeLevel < 0 {
		gradeLevel = 0
	}

	return readingEase, gradeLevel
}

// AnalyzeContentQuality generates content quality findings
func AnalyzeContentQuality(contentResults []ContentAnalysisResult, pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check readability issues
	difficultReading := []string{}
	veryDifficultReading := []string{}

	for _, content := range contentResults {
		// Flesch Reading Ease: 0-30 very difficult, 30-50 difficult, 50-60 fairly difficult
		if content.ReadabilityScore < 30 && content.WordCount > 100 {
			veryDifficultReading = append(veryDifficultReading, content.URL)
		} else if content.ReadabilityScore < 50 && content.WordCount > 100 {
			difficultReading = append(difficultReading, content.URL)
		}
	}

	if len(veryDifficultReading) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content_quality",
			Code:          "very_difficult_reading",
			Severity:      "high",
			Title:         "Pages with very difficult readability (Flesch score < 30)",
			Description:   "Content is very difficult to read. Consider simplifying for broader audience accessibility.",
			Evidence:      map[string]interface{}{"flesch_threshold": 30, "grade_level": "college graduate"},
			AffectedCount: len(veryDifficultReading),
			SampleURLs:    getSampleURLs(veryDifficultReading, 5),
			ImpactScore:   7,
			EffortScore:   6,
		})
	}

	if len(difficultReading) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content_quality",
			Code:          "difficult_reading",
			Severity:      "medium",
			Title:         "Pages with difficult readability (Flesch score 30-50)",
			Description:   "Content may be challenging for average readers. Consider simplifying complex sentences.",
			Evidence:      map[string]interface{}{"flesch_range": "30-50", "grade_level": "college"},
			AffectedCount: len(difficultReading),
			SampleURLs:    getSampleURLs(difficultReading, 5),
			ImpactScore:   5,
			EffortScore:   5,
		})
	}

	// Check for low keyword diversity (potential keyword stuffing)
	keywordStuffing := []string{}
	for _, content := range contentResults {
		if len(content.Keywords) > 0 && content.WordCount > 100 {
			// If top keyword exceeds 5% of content, flag it
			topKeywordDensity := content.Keywords[0].TF
			if topKeywordDensity > 0.05 {
				keywordStuffing = append(keywordStuffing, content.URL)
			}
		}
	}

	if len(keywordStuffing) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content_quality",
			Code:          "keyword_stuffing",
			Severity:      "high",
			Title:         "Potential keyword stuffing detected",
			Description:   "Pages with keyword density > 5% may be penalized by search engines.",
			Evidence:      map[string]interface{}{"density_threshold": "5%"},
			AffectedCount: len(keywordStuffing),
			SampleURLs:    getSampleURLs(keywordStuffing, 5),
			ImpactScore:   8,
			EffortScore:   4,
		})
	}

	return findings
}

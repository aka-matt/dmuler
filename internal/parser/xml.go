package parser

import (
	"os"
	"path/filepath"
	"strings"

	"dmuler/internal/models"
)

func ParseFile(path string) (*models.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Use a token-based approach to track line numbers for flow/sub-flow elements
	flows := trackFlowLineNumbers(string(data))

	return &models.File{
		Path:    path,
		Content: string(data),
		Flows:   flows,
	}, nil
}

// trackFlowLineNumbers parses the XML content and tracks line numbers for flow/sub-flow elements
func trackFlowLineNumbers(content string) []models.Flow {
	var flows []models.Flow
	lines := strings.Split(content, "\n")

	flowStartLine := -1
	flowName := ""
	inFlow := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check for flow start
		if strings.HasPrefix(trimmed, "<flow") && strings.Contains(trimmed, "name=") {
			flowStartLine = i + 1 // 1-indexed line number
			flowName = extractAttr(trimmed, "name")
			inFlow = true
		} else if strings.HasPrefix(trimmed, "<sub-flow") && strings.Contains(trimmed, "name=") {
			flowStartLine = i + 1
			flowName = extractAttr(trimmed, "name")
			inFlow = true
		}

		// Check for flow end (non-self-closing flow tags end with </flow> or </sub-flow>)
		if inFlow && (strings.HasPrefix(trimmed, "</flow>") || strings.HasPrefix(trimmed, "</sub-flow>")) {
			flows = append(flows, models.Flow{
				Name:      flowName,
				StartLine: flowStartLine,
				EndLine:   i + 1,
			})
			inFlow = false
			flowStartLine = -1
			flowName = ""
		}
	}

	// Handle case where flow extends to end of file without explicit closing tag
	if inFlow && flowStartLine > 0 {
		flows = append(flows, models.Flow{
			Name:      flowName,
			StartLine: flowStartLine,
			EndLine:   len(lines),
		})
	}

	return flows
}

// extractAttr extracts an attribute value from an XML-like tag string
func extractAttr(tag string, attrName string) string {
	idx := strings.Index(tag, attrName+"=\"")
	if idx == -1 {
		return ""
	}
	start := idx + len(attrName) + 2
	end := strings.Index(tag[start:], `"`)
	if end == -1 {
		return ""
	}
	return tag[start : start+end]
}

func ScanDirectory(dir string) ([]models.File, error) {
	var files []models.File

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Only process .xml files
		if !strings.HasSuffix(strings.ToLower(path), ".xml") {
			return nil
		}

		file, err := ParseFile(path)
		if err != nil {
			return err
		}

		files = append(files, *file)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

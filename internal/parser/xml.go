package parser

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"

	"dmuler/internal/models"
)

type muleXML struct {
	Flows    []FlowDef `xml:"flow"`
	SubFlows []FlowDef `xml:"sub-flow"`
}

type FlowDef struct {
	Name string `xml:"name,attr"`
}

func ParseFile(path string) (*models.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var m muleXML
	if err := xml.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	flows := make([]models.Flow, 0, len(m.Flows)+len(m.SubFlows))
	for _, f := range m.Flows {
		flows = append(flows, models.Flow{Name: f.Name})
	}
	for _, sf := range m.SubFlows {
		flows = append(flows, models.Flow{Name: sf.Name})
	}

	return &models.File{
		Path:    path,
		Content: string(data),
		Flows:   flows,
	}, nil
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

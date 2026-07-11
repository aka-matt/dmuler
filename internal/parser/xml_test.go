package parser

import (
	"os"
	"testing"
)

func TestParseMuleXML(t *testing.T) {
	content := `<?xml version="1.0" encoding="UTF-8"?>
<mule xmlns="http://www.mulesoft.org/schema/mule/core">
    <flow name="testFlow">
        <http:listener config="httpListener"/>
    </flow>
</mule>`

	tmpfile, _ := os.CreateTemp("", "test*.xml")
	tmpfile.WriteString(content)
	tmpfile.Close()
	defer os.Remove(tmpfile.Name())

	file, err := ParseFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(file.Flows) != 1 {
		t.Errorf("expected 1 flow, got %d", len(file.Flows))
	}
	if file.Flows[0].Name != "testFlow" {
		t.Errorf("expected flow name 'testFlow', got '%s'", file.Flows[0].Name)
	}
}

func TestParseMuleXMLMultipleFlows(t *testing.T) {
	content := `<?xml version="1.0" encoding="UTF-8"?>
<mule xmlns="http://www.mulesoft.org/schema/mule/core">
    <flow name="flowOne">
        <http:listener config="httpListener"/>
    </flow>
    <flow name="flowTwo">
        <http:request config="httpRequest"/>
    </flow>
    <sub-flow name="subFlowOne">
        <logger/>
    </sub-flow>
</mule>`

	tmpfile, _ := os.CreateTemp("", "test*.xml")
	tmpfile.WriteString(content)
	tmpfile.Close()
	defer os.Remove(tmpfile.Name())

	file, err := ParseFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(file.Flows) != 3 {
		t.Errorf("expected 3 flows, got %d", len(file.Flows))
	}
	if file.Path == "" {
		t.Errorf("expected Path to be set")
	}
	if file.Content == "" {
		t.Errorf("expected Content to be set")
	}
}

func TestScanDirectory(t *testing.T) {
	// Create a temp directory structure
	tmpdir, err := os.MkdirTemp("", "muletest*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpdir)

	// Create some XML files
	file1, _ := os.CreateTemp(tmpdir, "test1*.xml")
	file1.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<mule xmlns="http://www.mulesoft.org/schema/mule/core">
    <flow name="flow1"><logger/></flow>
</mule>`)
	file1.Close()

	file2, _ := os.CreateTemp(tmpdir, "test2*.xml")
	file2.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<mule xmlns="http://www.mulesoft.org/schema/mule/core">
    <flow name="flow2"><logger/></flow>
</mule>`)
	file2.Close()

	// Create a subdirectory with an XML file
	subdir := tmpdir + "/subdir"
	os.Mkdir(subdir, 0755)
	file3, _ := os.CreateTemp(subdir, "test3*.xml")
	file3.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<mule xmlns="http://www.mulesoft.org/schema/mule/core">
    <flow name="flow3"><logger/></flow>
</mule>`)
	file3.Close()

	// Create a non-XML file that should be ignored
	nonXml, _ := os.CreateTemp(tmpdir, "test*.txt")
	nonXml.WriteString("not xml")
	nonXml.Close()

	files, err := ScanDirectory(tmpdir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 3 {
		t.Errorf("expected 3 files, got %d", len(files))
	}
}

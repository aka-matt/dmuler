package models

type Severity string

const (
    SeverityError   Severity = "error"
    SeverityWarning Severity = "warning"
    SeverityInfo    Severity = "suggestion"
)

type Category string

const (
    CategoryArchitecture    Category = "architecture"
    CategoryMaintainability Category = "maintainability"
    CategoryPerformance     Category = "performance"
    CategorySecurity        Category = "security"
)

type Finding struct {
    Severity Severity
    Category Category
    Message  string
    File     string
    Line     int
}

package models

type Priority string

const (
	LOW    Priority = "LOW"
	MEDIUM Priority = "MEDIUM"
	HIGH   Priority = "HIGH"
	URGENT Priority = "URGENT"
)

// Validation de la priorité
func (p Priority) IsValid() bool {
	switch p {
	case LOW, MEDIUM, HIGH, URGENT:
		return true
	default:
		return false
	}
}

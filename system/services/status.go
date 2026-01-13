// Service Status (system/services/status.go)

package services

type Status string

const (
	Active   Status = "active"
	Inactive Status = "inactive"
	Failed   Status = "failed"
	Unknown  Status = "unknown"
)

func parseStatus(statusStr string) Status {
	switch statusStr {
	case "active", "running":
		return Active
	case "inactive", "dead":
		return Inactive
	case "failed":
		return Failed
	default:
		return Unknown
	}
}

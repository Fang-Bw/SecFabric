package dispatch

import (
	"errors"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
)

// Messages are platform constants, never upstream text or exception messages.
func failureMessage(code string) string {
	switch code {
	case "":
		return ""
	case "SF_PRECHECK_FAILED":
		return "Ticket request failed its precheck"
	case "SF_UPSTREAM_HTTP":
		return "Ticket service rejected the request"
	case "SF_UPSTREAM_FORBIDDEN", "SF_UPSTREAM_AUTH":
		return "Ticket service denied access; check its credentials and permissions"
	case "SF_UPSTREAM_NOT_FOUND":
		return "Ticket service does not provide the requested endpoint"
	case "SF_UPSTREAM_UNAVAILABLE":
		return "Ticket service is unavailable"
	case "SF_UPSTREAM_ERROR":
		return "Ticket service could not complete the operation; check its input and referenced resources"
	case "SF_UPSTREAM_PROTOCOL", "SF_OUTPUT_SCHEMA":
		return "Ticket service returned an unexpected response format"
	case "SF_EXECUTION_FAILED":
		return "Ticket operation could not be completed"
	case "SF_GUARD_REASON":
		return "Reason must contain at least four characters and at most 4096 bytes"
	case "SF_UPSTREAM_TIMEOUT":
		return "Ticket service timed out; inspect the change before retrying"
	case "SF_CAPABILITY_UNSUPPORTED":
		return "The target does not support this ticket capability or type"
	case "SF_FORBIDDEN", "SF_SCOPE_DENIED":
		return "The initiating identity no longer has access"
	case "SF_UNAUTHENTICATED":
		return "The initiating identity is unavailable"
	case "SF_NOT_FOUND":
		return "A required resource is unavailable"
	case "SF_GUARD_RATE":
		return "Dispatch rate limit reached for this caller and capability"
	case "SF_VERIFY_FAILED":
		return "Ticket verification failed"
	case "SF_EXPR_EVAL", "SF_EXPR_LIMIT":
		return "Ticket operation could not be evaluated"
	case "SF_INVALID_ARGUMENT", "SF_INPUT_INVALID":
		return "Ticket request is invalid"
	case "SF_CONFLICT":
		return "Ticket request conflicts with an existing operation"
	default:
		return "Ticket change could not be completed; inspect its change details"
	}
}
func safeFailureCode(code string) string {
	switch code {
	case "", "SF_PRECHECK_FAILED", "SF_UPSTREAM_HTTP", "SF_UPSTREAM_FORBIDDEN", "SF_UPSTREAM_NOT_FOUND", "SF_UPSTREAM_UNAVAILABLE", "SF_UPSTREAM_ERROR", "SF_UPSTREAM_PROTOCOL", "SF_UPSTREAM_AUTH", "SF_EXECUTION_FAILED", "SF_OUTPUT_SCHEMA", "SF_GUARD_REASON", "SF_UPSTREAM_TIMEOUT", "SF_CAPABILITY_UNSUPPORTED", "SF_FORBIDDEN", "SF_SCOPE_DENIED", "SF_UNAUTHENTICATED", "SF_NOT_FOUND", "SF_GUARD_RATE", "SF_VERIFY_FAILED", "SF_EXPR_EVAL", "SF_EXPR_LIMIT", "SF_INVALID_ARGUMENT", "SF_INPUT_INVALID", "SF_CONFLICT", "SF_INTERNAL":
		return code
	default:
		return "SF_INTERNAL"
	}
}
func errorFailureCode(err error) string {
	var safe *auth.Error
	if errors.As(err, &safe) {
		return safeFailureCode(safe.Code)
	}
	return "SF_INTERNAL"
}
func detailFailureCode(d change.Detail) string {
	for _, target := range d.Targets {
		if target.ErrorCode != "" {
			return safeFailureCode(target.ErrorCode)
		}
	}
	if d.Error != "" {
		return safeFailureCode(d.Error)
	}
	for _, target := range d.Plan {
		if target.ErrorCode != "" {
			return safeFailureCode(target.ErrorCode)
		}
	}
	return "SF_INTERNAL"
}

func recordFailureCode(row model.DispatchRecord) string {
	if row.FailureCode == "" && (row.Result == "failed" || row.Result == "blocked") {
		return "SF_INTERNAL"
	}
	return safeFailureCode(row.FailureCode)
}

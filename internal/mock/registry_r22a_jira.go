package mock

import "github.com/JimWen/secfabric/internal/mock/vendors/itsm/jira"

func init() {
	values := map[string]any{"canceled_status": "Canceled", "reopened_status": "Open", "email": "fake-jira@example.invalid", "project_key": "SF", "priority_p1": "Highest", "priority_p2": "High", "priority_p3": "Medium", "priority_p4": "Low", "resolve_transition": "Resolve Issue", "close_transition": "Close Issue", "cancel_transition": "Cancel Issue", "reopen_transition": "Reopen Issue", "resolution_name": "Done", "internal_role": "Administrators", "assignment_group_field": "customfield_10001", "category_field": "customfield_10002", "external_ref_field": "customfield_10003"}
	for _, kind := range []string{"incident", "service_request", "change", "problem", "task"} {
		values["issue_type_"+kind] = "Task"
	}
	capabilities := []string{"device.health", "ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"}
	Register(Definition{ID: "itsm/jira-cloud-v3", Demo: vendorDemo(values, "api_token"), Auth: []string{"Basic email/API token"}, Pagination: []string{"nextPageToken"}, Capabilities: capabilities, Datasets: []string{"incident-task"}}, vendor(jira.NewCloud))
	Register(Definition{ID: "itsm/jira-dc-v2", Demo: vendorDemo(values, "api_token"), Auth: []string{"Bearer PAT"}, Pagination: []string{"startAt/maxResults"}, Capabilities: capabilities, Datasets: []string{"incident-task"}}, vendor(jira.NewDC))
}

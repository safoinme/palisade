package models

type PolicySource string

const (
	PolicySourceBuiltin PolicySource = "builtin"
	PolicySourceCustom  PolicySource = "custom"
)

type PolicyResult string

const (
	PolicyResultPass             PolicyResult = "pass"
	PolicyResultWarn             PolicyResult = "warn"
	PolicyResultApprovalRequired PolicyResult = "approval_required"
	PolicyResultFail             PolicyResult = "fail"
)

type PolicyReport struct {
	Name              string       `json:"name"`
	Source            PolicySource `json:"source"`
	Result            PolicyResult `json:"result"`
	Messages          []string     `json:"messages,omitempty"`
	AffectedResources []string     `json:"affected_resources,omitempty"`
}

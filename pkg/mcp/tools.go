package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerTools() {
	s.mcpServer.AddTool(terraformPlanTool(), s.handleTerraformPlan)
	s.mcpServer.AddTool(terraformApplyTool(), s.handleTerraformApply)
	s.mcpServer.AddTool(kubectlPlanTool(), s.handleKubectlPlan)
	s.mcpServer.AddTool(kubectlApplyTool(), s.handleKubectlApply)
	s.mcpServer.AddTool(blastRadiusTool(), s.handleBlastRadius)
	s.mcpServer.AddTool(checkPolicyTool(), s.handleCheckPolicy)
	s.mcpServer.AddTool(stateListTool(), s.handleStateList)
	s.mcpServer.AddTool(approveOperationTool(), s.handleApproveOperation)
}

func terraformPlanTool() mcp.Tool {
	return mcp.NewTool("terraform_plan",
		mcp.WithDescription("Run terraform plan, analyze blast radius, evaluate policies, and produce a decision. Returns operation details including whether approval is required."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("working_dir",
			mcp.Required(),
			mcp.Description("Path to the Terraform working directory"),
		),
		mcp.WithObject("vars",
			mcp.Description("Terraform input variables as key-value pairs"),
		),
		mcp.WithArray("targets",
			mcp.Description("List of resource addresses to target"),
			mcp.WithStringItems(),
		),
		mcp.WithArray("var_files",
			mcp.Description("List of .tfvars file paths"),
			mcp.WithStringItems(),
		),
	)
}

func terraformApplyTool() mcp.Tool {
	return mcp.NewTool("terraform_apply",
		mcp.WithDescription("Apply a previously planned Terraform operation. Requires a valid approval token. Snapshots state before applying."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithString("operation_id",
			mcp.Required(),
			mcp.Description("The operation ID from a previous terraform_plan call"),
		),
	)
}

func blastRadiusTool() mcp.Tool {
	return mcp.NewTool("blast_radius",
		mcp.WithDescription("Analyze a Terraform plan JSON file and compute the blast radius score, risk level, and per-resource breakdown."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("plan_json_path",
			mcp.Required(),
			mcp.Description("Path to the Terraform plan JSON file"),
		),
	)
}

func checkPolicyTool() mcp.Tool {
	return mcp.NewTool("check_policy",
		mcp.WithDescription("Evaluate OPA/Rego policies against a Terraform plan JSON file. Returns pass/fail/warn results per policy."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("plan_json_path",
			mcp.Required(),
			mcp.Description("Path to the Terraform plan JSON file"),
		),
		mcp.WithArray("policy_filter",
			mcp.Description("Optional list of policy names to evaluate (evaluates all if empty)"),
			mcp.WithStringItems(),
		),
	)
}

func stateListTool() mcp.Tool {
	return mcp.NewTool("state_list",
		mcp.WithDescription("List all resources currently tracked in Terraform state for the given working directory."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("working_dir",
			mcp.Required(),
			mcp.Description("Path to the Terraform working directory"),
		),
	)
}

func kubectlPlanTool() mcp.Tool {
	return mcp.NewTool("kubectl_plan",
		mcp.WithDescription("Run kubectl dry-run, analyze blast radius, evaluate policies, and produce a decision. Returns operation details including whether approval is required."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("working_dir",
			mcp.Required(),
			mcp.Description("Path to the directory containing Kubernetes manifests"),
		),
	)
}

func kubectlApplyTool() mcp.Tool {
	return mcp.NewTool("kubectl_apply",
		mcp.WithDescription("Apply Kubernetes manifests from a previously planned operation. Requires approval if the plan indicated REVIEW."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithString("operation_id",
			mcp.Required(),
			mcp.Description("The operation ID from a previous kubectl_plan call"),
		),
	)
}

func approveOperationTool() mcp.Tool {
	return mcp.NewTool("approve_operation",
		mcp.WithDescription("Generate an approval token for a pending operation, allowing it to proceed to terraform apply."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("operation_id",
			mcp.Required(),
			mcp.Description("The operation ID to approve"),
		),
		mcp.WithString("approver",
			mcp.Description("Identity of the approver (defaults to \"mcp-client\")"),
		),
	)
}

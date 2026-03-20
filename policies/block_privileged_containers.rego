package palisade.terraform

import rego.v1

# Deny resources that define containers with securityContext.privileged: true.
# Checks Pods, Deployments, StatefulSets, DaemonSets, Jobs, and ReplicaSets.

_bpc_workload_types_terraform := {
	"kubernetes_pod",
	"kubernetes_pod_v1",
	"kubernetes_deployment",
	"kubernetes_deployment_v1",
	"kubernetes_stateful_set",
	"kubernetes_stateful_set_v1",
	"kubernetes_daemon_set",
	"kubernetes_daemon_set_v1",
	"kubernetes_job",
	"kubernetes_job_v1",
	"kubernetes_replica_set",
}

_bpc_workload_types_normalized := {
	"Pod",
	"Deployment",
	"StatefulSet",
	"DaemonSet",
	"Job",
	"ReplicaSet",
}

deny contains msg if {
	some rc in input.resource_changes
	_bpc_is_workload(rc)
	_bpc_actions_include_create_or_update(rc)
	after := _bpc_after(rc)
	some container in _bpc_all_containers(after)
	container.securityContext.privileged == true
	msg := sprintf("Resource '%s' has a privileged container; privileged containers are blocked", [rc.address])
}

_bpc_is_workload(rc) if {
	not input.tool
	rc.type in _bpc_workload_types_terraform
}

_bpc_is_workload(rc) if {
	input.tool
	rc.type in _bpc_workload_types_normalized
}

_bpc_actions_include_create_or_update(rc) if {
	not input.tool
	rc.change.actions[_] in ["create", "update"]
}

_bpc_actions_include_create_or_update(rc) if {
	input.tool
	rc.action in ["create", "update"]
}

_bpc_after(rc) := rc.change.after if {
	not input.tool
}

_bpc_after(rc) := rc.after if {
	input.tool
}

# Collect all containers from various spec locations.
# Pod-level: spec.containers, spec.initContainers
# Workload-level: spec.template.spec.containers, spec.template.spec.initContainers

_bpc_all_containers(after) := array.concat(containers, init_containers) if {
	spec := object.get(after, "spec", {})
	template := object.get(spec, "template", {})
	template_spec := object.get(template, "spec", {})
	containers := object.get(template_spec, "containers", [])
	init_containers := object.get(template_spec, "initContainers", [])
	count(containers) + count(init_containers) > 0
} else := array.concat(containers, init_containers) if {
	spec := object.get(after, "spec", {})
	containers := object.get(spec, "containers", [])
	init_containers := object.get(spec, "initContainers", [])
}

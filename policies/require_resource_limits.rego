package palisade.terraform

import rego.v1

# Warn on containers that do not have CPU or memory resource limits set.
# Checks Pods, Deployments, StatefulSets, DaemonSets, Jobs, and ReplicaSets.

_rrl_workload_types_terraform := {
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
}

_rrl_workload_types_normalized := {
	"Pod",
	"Deployment",
	"StatefulSet",
	"DaemonSet",
	"Job",
	"ReplicaSet",
}

warn contains msg if {
	some rc in input.resource_changes
	_rrl_is_workload(rc)
	_rrl_actions_include_create_or_update(rc)
	after := _rrl_after(rc)
	some container in _rrl_all_containers(after)
	not _has_cpu_limit(container)
	msg := sprintf("Container '%s' in resource '%s' is missing a CPU limit", [object.get(container, "name", "<unnamed>"), rc.address])
}

warn contains msg if {
	some rc in input.resource_changes
	_rrl_is_workload(rc)
	_rrl_actions_include_create_or_update(rc)
	after := _rrl_after(rc)
	some container in _rrl_all_containers(after)
	not _has_memory_limit(container)
	msg := sprintf("Container '%s' in resource '%s' is missing a memory limit", [object.get(container, "name", "<unnamed>"), rc.address])
}

_has_cpu_limit(container) if {
	container.resources.limits.cpu
}

_has_memory_limit(container) if {
	container.resources.limits.memory
}

_rrl_is_workload(rc) if {
	not input.tool
	rc.type in _rrl_workload_types_terraform
}

_rrl_is_workload(rc) if {
	input.tool
	rc.type in _rrl_workload_types_normalized
}

_rrl_actions_include_create_or_update(rc) if {
	not input.tool
	rc.change.actions[_] in ["create", "update"]
}

_rrl_actions_include_create_or_update(rc) if {
	input.tool
	rc.action in ["create", "update"]
}

_rrl_after(rc) := rc.change.after if {
	not input.tool
}

_rrl_after(rc) := rc.after if {
	input.tool
}

_rrl_all_containers(after) := array.concat(containers, init_containers) if {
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

package tool

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FindManifests discovers Kubernetes YAML manifests in the given directory.
func FindManifests(dir string) ([]string, error) {
	var manifests []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %q: %w", dir, err)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			path := filepath.Join(dir, name)
			if IsKubernetesManifest(path) {
				manifests = append(manifests, path)
			}
		}
	}

	return manifests, nil
}

// IsKubernetesManifest checks if a file looks like a Kubernetes manifest
// by scanning for apiVersion and kind fields.
func IsKubernetesManifest(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	hasAPIVersion := false
	hasKind := false
	lines := 0

	for scanner.Scan() && lines < 50 {
		line := strings.TrimSpace(scanner.Text())
		lines++

		if strings.HasPrefix(line, "apiVersion:") {
			hasAPIVersion = true
		}
		if strings.HasPrefix(line, "kind:") {
			hasKind = true
		}
		if hasAPIVersion && hasKind {
			return true
		}
	}

	return false
}

// kubectlDryRunItem represents a single item from kubectl dry-run JSON output.
type kubectlDryRunItem struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
}

// kubectlDryRunList represents a list response from kubectl dry-run.
type kubectlDryRunList struct {
	Kind       string              `json:"kind"`
	APIVersion string              `json:"apiVersion"`
	Items      []json.RawMessage   `json:"items"`
}

// ParseDryRunOutput parses kubectl dry-run JSON output into NormalizedChanges.
// The output can be a single item or a List.
func ParseDryRunOutput(data []byte, action Action) ([]NormalizedChange, error) {
	// Try as a list first
	var list kubectlDryRunList
	if err := json.Unmarshal(data, &list); err == nil && list.Kind != "" && list.Items != nil {
		var changes []NormalizedChange
		for _, itemRaw := range list.Items {
			var item kubectlDryRunItem
			if err := json.Unmarshal(itemRaw, &item); err != nil {
				return nil, fmt.Errorf("parsing list item: %w", err)
			}
			changes = append(changes, kubectlItemToChange(item, action, itemRaw))
		}
		return changes, nil
	}

	// Try as single item
	var item kubectlDryRunItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("parsing kubectl output: %w", err)
	}

	if item.Kind == "" {
		return nil, fmt.Errorf("invalid kubectl output: missing kind")
	}

	return []NormalizedChange{kubectlItemToChange(item, action, data)}, nil
}

func kubectlItemToChange(item kubectlDryRunItem, action Action, raw json.RawMessage) NormalizedChange {
	ns := item.Metadata.Namespace
	if ns == "" {
		ns = "default"
	}

	address := fmt.Sprintf("%s/%s/%s", ns, item.Kind, item.Metadata.Name)

	apiGroup := ""
	if parts := strings.Split(item.APIVersion, "/"); len(parts) == 2 {
		apiGroup = parts[0]
	}
	resourceType := apiGroup
	if resourceType != "" {
		resourceType += "/"
	}
	resourceType += item.Kind

	var before, after json.RawMessage
	switch action {
	case ActionCreate:
		after = raw
	case ActionDelete:
		before = raw
	case ActionUpdate:
		after = raw
	}

	return NormalizedChange{
		Address:      address,
		ResourceType: resourceType,
		Action:       action,
		Provider:     "kubernetes",
		Before:       before,
		After:        after,
	}
}

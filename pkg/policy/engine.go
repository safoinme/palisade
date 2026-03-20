package policy

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/open-policy-agent/opa/rego"
	"github.com/open-policy-agent/opa/storage"
	"github.com/open-policy-agent/opa/storage/inmem"

	"github.com/safoinme/palisade/pkg/models"
)

var ruleQueries = map[string][]string{
	"deny": {
		"data.palisade.deny",
		"data.palisade.terraform.deny",
	},
	"approve": {
		"data.palisade.approve",
		"data.palisade.terraform.approve",
	},
	"warn": {
		"data.palisade.warn",
		"data.palisade.terraform.warn",
	},
}

type policyModule struct {
	name    string
	content string
	source  models.PolicySource
}

// Engine evaluates Rego policies against Terraform plans using embedded OPA.
type Engine struct {
	policies   []policyModule
	bundleHash string
}

// NewEngine loads policies from the builtin and custom directories.
func NewEngine(builtinDir, customDir string) (*Engine, error) {
	e := &Engine{}

	if builtinDir != "" {
		builtin, err := LoadPolicies(builtinDir)
		if err != nil {
			return nil, fmt.Errorf("loading builtin policies: %w", err)
		}
		for name, content := range builtin {
			e.policies = append(e.policies, policyModule{
				name:    strings.TrimSuffix(name, ".rego"),
				content: content,
				source:  models.PolicySourceBuiltin,
			})
		}
	}

	if customDir != "" {
		if info, err := os.Stat(customDir); err == nil && info.IsDir() {
			custom, err := LoadPolicies(customDir)
			if err != nil {
				return nil, fmt.Errorf("loading custom policies: %w", err)
			}
			for name, content := range custom {
				e.policies = append(e.policies, policyModule{
					name:    strings.TrimSuffix(name, ".rego"),
					content: content,
					source:  models.PolicySourceCustom,
				})
			}
		}
	}

	sort.Slice(e.policies, func(i, j int) bool {
		return e.policies[i].name < e.policies[j].name
	})

	e.bundleHash = computeHash(e.policies)

	return e, nil
}

func computeHash(policies []policyModule) string {
	h := sha256.New()
	for _, p := range policies {
		h.Write([]byte(p.name))
		h.Write([]byte(p.content))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// BundleHash returns the SHA-256 hash of all loaded policy content.
func (e *Engine) BundleHash() string {
	return e.bundleHash
}

// Evaluate runs all loaded policies against the given Terraform plan JSON.
func (e *Engine) Evaluate(planJSON []byte, configData map[string]interface{}) ([]models.PolicyReport, error) {
	var input interface{}
	if err := json.Unmarshal(planJSON, &input); err != nil {
		return nil, fmt.Errorf("parsing plan JSON: %w", err)
	}

	storeData := map[string]interface{}{}
	if configData != nil {
		storeData["config"] = configData
	}
	store := inmem.NewFromObject(storeData)

	ctx := context.Background()
	reports := make([]models.PolicyReport, 0, len(e.policies))

	for _, p := range e.policies {
		report, err := evaluatePolicy(ctx, p, input, store)
		if err != nil {
			return nil, fmt.Errorf("evaluating policy %s: %w", p.name, err)
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func evaluatePolicy(ctx context.Context, p policyModule, input interface{}, store storage.Store) (models.PolicyReport, error) {
	report := models.PolicyReport{
		Name:   p.name,
		Source: p.source,
		Result: models.PolicyResultPass,
	}

	denyMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, ruleQueries["deny"], input, store)
	if err != nil {
		return report, err
	}

	approveMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, ruleQueries["approve"], input, store)
	if err != nil {
		return report, err
	}

	warnMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, ruleQueries["warn"], input, store)
	if err != nil {
		return report, err
	}

	if len(denyMsgs) > 0 {
		report.Result = models.PolicyResultFail
		report.Messages = denyMsgs
	} else if len(approveMsgs) > 0 {
		report.Result = models.PolicyResultApprovalRequired
		report.Messages = approveMsgs
	} else if len(warnMsgs) > 0 {
		report.Result = models.PolicyResultWarn
		report.Messages = warnMsgs
	}

	return report, nil
}

func evalRuleSet(ctx context.Context, moduleName, moduleContent string, queries []string, input interface{}, store storage.Store) ([]string, error) {
	msgSet := make(map[string]struct{})

	for _, query := range queries {
		r := rego.New(
			rego.Query(query),
			rego.Module(moduleName, moduleContent),
			rego.Input(input),
			rego.Store(store),
		)

		rs, err := r.Eval(ctx)
		if err != nil {
			return nil, err
		}

		if len(rs) == 0 || len(rs[0].Expressions) == 0 {
			continue
		}

		val := rs[0].Expressions[0].Value
		switch v := val.(type) {
		case []interface{}:
			for _, item := range v {
				if s, ok := item.(string); ok {
					msgSet[s] = struct{}{}
				}
			}
		}
	}

	msgs := make([]string, 0, len(msgSet))
	for msg := range msgSet {
		msgs = append(msgs, msg)
	}
	sort.Strings(msgs)
	return msgs, nil
}

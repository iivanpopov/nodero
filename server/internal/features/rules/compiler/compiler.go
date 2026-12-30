package compiler

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"server/internal/core/domain"

	"github.com/google/uuid"
)

// Fixed UUID v5 namespace so semantically identical compiled rules always get the same AppLocker ID.
var NoderoNamespaceUUID = uuid.MustParse("a3f4c820-9b1e-4d7c-8e62-5c1b0a9d3f41")

// conditionKey builds a collision-free key from an already-normalized condition
// (NUL-separated so values cannot bleed across fields).
func conditionKey(condType domain.RuleConditionType, cond domain.RuleCondition) string {
	switch condType {
	case domain.RuleConditionPublisher:
		p := cond.Publisher
		return strings.Join([]string{
			"publisher",
			p.Publisher,
			p.Product,
			p.Binary,
			p.MinVersion,
			p.MaxVersion,
		}, "\x00")
	case domain.RuleConditionHash:
		h := cond.Hash
		return strings.Join([]string{
			"hash",
			h.Algorithm,
			h.Hash,
			strings.ToLower(h.FileName),
			strconv.FormatInt(h.FileLength, 10),
		}, "\x00")
	}
	return ""
}

func CompileRule(rule domain.Rule, vars map[string][]string) ([]domain.CompiledRule, error) {
	parsed, err := ParseRule(rule)
	if err != nil {
		return nil, err
	}
	return parsed.Compile(vars)
}

func (p ParsedRule) Compile(vars map[string][]string) ([]domain.CompiledRule, error) {
	rule := p.Rule
	compile := func(condition domain.RuleCondition, key string) domain.CompiledRule {
		fullKey := ruleKey(rule.Collection, rule.Action, rule.UserOrGroupSID, rule.ConditionType, key)
		return domain.CompiledRule{
			UUID:           uuid.NewSHA1(NoderoNamespaceUUID, []byte(fullKey)),
			Collection:     rule.Collection,
			Action:         rule.Action,
			ConditionType:  rule.ConditionType,
			Condition:      condition,
			UserOrGroupSID: rule.UserOrGroupSID,
			SourceRuleID:   rule.ID,
			CanonicalKey:   fullKey,
		}
	}

	if rule.ConditionType != domain.RuleConditionPath {
		return []domain.CompiledRule{compile(rule.Condition, conditionKey(rule.ConditionType, rule.Condition))}, nil
	}
	values, err := p.expansionValues(vars)
	if err != nil {
		return nil, err
	}
	var out []domain.CompiledRule
	for _, pattern := range p.expandPaths(values) {
		condition := domain.RuleCondition{Path: &domain.RulePathCondition{Pattern: pattern}}
		out = append(out, compile(condition, "path:"+strings.ToLower(pattern)))
	}
	return out, nil
}

// CompilePolicy builds a deterministic, deduplicated policy for a single device.
// On CanonicalKey collisions the first is_active rule wins; output is sorted by CanonicalKey.
func CompilePolicy(rules []domain.Rule, vars map[string][]string) ([]domain.CompiledRule, error) {
	seen := make(map[string]domain.CompiledRule, len(rules))

	for _, rule := range rules {
		if !rule.IsActive {
			continue
		}
		compiled, err := CompileRule(rule, vars)
		if err != nil {
			return nil, fmt.Errorf("rule %d (%s): %w", rule.ID, rule.Name, err)
		}
		for _, cr := range compiled {
			if _, exists := seen[cr.CanonicalKey]; exists {
				continue
			}
			if len(seen) >= domain.MaxDeviceRules {
				return nil, templateErrorf("compiled policy exceeds %d rules limit; narrow rules or split variables", domain.MaxDeviceRules)
			}
			seen[cr.CanonicalKey] = cr
		}
	}

	result := make([]domain.CompiledRule, 0, len(seen))
	for _, cr := range seen {
		result = append(result, cr)
	}
	slices.SortFunc(result, func(a, b domain.CompiledRule) int {
		return strings.Compare(a.CanonicalKey, b.CanonicalKey)
	})
	return result, nil
}

func NormalizeVariableValues(values []string) []string {
	unique := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))

	for _, value := range values {
		normalized := NormalizeWindowsPath(value)
		key := strings.ToLower(normalized)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, normalized)
	}

	return unique
}

// CheckExpansion verifies references and the fan-out limit without building paths or UUIDs.
func (p ParsedRule) CheckExpansion(vars map[string][]string) error {
	_, err := p.expansionValues(vars)
	return err
}

func (p ParsedRule) expansionValues(vars map[string][]string) (map[string][]string, error) {
	values := make(map[string][]string)
	total := 1
	for _, token := range p.tokens {
		name := token.Name
		if _, seen := values[name]; seen {
			continue
		}
		if builtin, ok := domain.BuiltinVariables[name]; ok {
			values[name] = []string{builtin}
			continue
		}
		if len(vars[name]) == 0 {
			return nil, &domain.UnknownVariableError{Name: name}
		}
		values[name] = NormalizeVariableValues(vars[name])
		if total > domain.MaxTemplateFanOut/len(values[name]) {
			return nil, templateErrorf("rule expands to more than %d rules (limit %d); narrow the pattern or split variables", domain.MaxTemplateFanOut, domain.MaxTemplateFanOut)
		}
		total *= len(values[name])
	}
	return values, nil
}

// Choose once per name in first-appearance order. Repeated occurrences reuse
// that choice, while distinct variables form a Cartesian product.
func (p ParsedRule) expandPaths(values map[string][]string) []string {
	pattern := p.Rule.Condition.Path.Pattern
	if len(p.tokens) == 0 {
		return []string{pattern}
	}
	var paths []string
	seen := make(map[string]bool)
	chosen := make(map[string]string)
	var expand func(int)
	expand = func(i int) {
		for ; i < len(p.tokens); i++ {
			name := p.tokens[i].Name
			if _, ok := chosen[name]; ok {
				continue
			}
			for _, value := range values[name] {
				chosen[name] = value
				expand(i + 1)
			}
			delete(chosen, name)
			return
		}
		var b strings.Builder
		pos := 0
		for _, token := range p.tokens {
			b.WriteString(pattern[pos:token.Start])
			b.WriteString(chosen[token.Name])
			pos = token.End
		}
		b.WriteString(pattern[pos:])
		// Substitution can introduce adjacent separators at token boundaries.
		path := NormalizeWindowsPath(b.String())
		key := strings.ToLower(path)
		if !seen[key] {
			seen[key] = true
			paths = append(paths, path)
		}
	}
	expand(0)
	return paths
}

// NormalizeWindowsPath trims spaces, normalizes '/' to '\', and collapses inner double backslashes
// while preserving a leading UNC prefix ("\\").
func NormalizeWindowsPath(raw string) string {
	s := strings.ReplaceAll(strings.TrimSpace(raw), "/", `\`)
	isUNC := strings.HasPrefix(s, `\\`)
	var b strings.Builder
	b.Grow(len(s))
	prevSlash := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\\' {
			if prevSlash && !(isUNC && i == 1) {
				continue
			}
			prevSlash = true
		} else {
			prevSlash = false
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func ruleKey(
	collection domain.RuleCollection,
	action domain.RuleAction,
	sid string,
	condType domain.RuleConditionType,
	condKey string,
) string {
	return strings.Join([]string{string(collection), string(action), sid, string(condType), condKey}, "\x00")
}

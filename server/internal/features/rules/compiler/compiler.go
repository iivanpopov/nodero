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

func ExpandPattern(pattern string, vars map[string][]string) ([]string, error) {
	trimmed := strings.TrimSpace(pattern)
	tokens, err := ExtractVarTokens(trimmed)
	if err != nil {
		return nil, err
	}
	return expandTokens(trimmed, tokens, vars)
}

// CanonicalizeCondition normalizes conditions to AppLocker formats and returns a collision-free
// key (NUL-separated so values cannot bleed across fields).
func CanonicalizeCondition(condType domain.RuleConditionType, cond domain.RuleCondition) (domain.RuleCondition, string) {
	switch condType {
	case domain.RuleConditionPath:
		pattern := NormalizeWindowsPath(cond.Path.Pattern)
		normalized := domain.RuleCondition{
			Path: &domain.RulePathCondition{Pattern: pattern},
		}
		// Lowercase in key only: Windows/AppLocker path matching is case-insensitive.
		return normalized, "path:" + strings.ToLower(pattern)

	case domain.RuleConditionPublisher:
		p := cond.Publisher
		minV := strings.TrimSpace(p.MinVersion)
		if minV == "" {
			minV = "0.0.0.0"
		}
		maxV := strings.TrimSpace(p.MaxVersion)
		if maxV == "" {
			maxV = "*"
		}
		// Uppercase fields match Windows AppLocker XML exports; empty bounds become 0.0.0.0..*.
		normalized := domain.RuleCondition{
			Publisher: &domain.RulePublisherCondition{
				Publisher:  strings.ToUpper(strings.TrimSpace(p.Publisher)),
				Product:    strings.ToUpper(strings.TrimSpace(p.Product)),
				Binary:     strings.ToUpper(strings.TrimSpace(p.Binary)),
				MinVersion: minV,
				MaxVersion: maxV,
			},
		}
		np := normalized.Publisher
		key := strings.Join([]string{
			"publisher",
			np.Publisher,
			np.Product,
			np.Binary,
			np.MinVersion,
			np.MaxVersion,
		}, "\x00")
		return normalized, key

	case domain.RuleConditionHash:
		h := cond.Hash
		hexHash := strings.ToUpper(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(h.Hash), "0x"), "0X"))
		fileName := strings.TrimSpace(h.FileName)
		// AppLocker XML expects Data as "0x" + uppercase SHA256 hex.
		normalized := domain.RuleCondition{
			Hash: &domain.RuleHashCondition{
				Algorithm:  "SHA256",
				Hash:       "0x" + hexHash,
				FileName:   fileName,
				FileLength: h.FileLength,
			},
		}
		key := strings.Join([]string{
			"hash",
			"SHA256",
			"0x" + hexHash,
			strings.ToLower(fileName),
			strconv.FormatInt(h.FileLength, 10),
		}, "\x00")
		return normalized, key
	}

	return cond, ""
}

func DeterministicRuleUUID(
	collection domain.RuleCollection,
	action domain.RuleAction,
	sid string,
	condType domain.RuleConditionType,
	canonicalKey string,
) uuid.UUID {
	payload := strings.Join([]string{string(collection), string(action), sid, string(condType), canonicalKey}, "\x00")
	return uuid.NewSHA1(NoderoNamespaceUUID, []byte(payload))
}

func CompileRule(rule domain.Rule, vars map[string][]string) ([]domain.CompiledRule, error) {
	tokens, _, err := validateRuleAndTokens(rule)
	if err != nil {
		return nil, err
	}

	sid := strings.TrimSpace(rule.UserOrGroupSID)
	if sid == "" {
		sid = domain.DefaultRuleSID
	}

	if rule.ConditionType != domain.RuleConditionPath {
		normCond, condKey := CanonicalizeCondition(rule.ConditionType, rule.Condition)
		fullKey := ruleKey(rule.Collection, rule.Action, sid, rule.ConditionType, condKey)
		return []domain.CompiledRule{{
			UUID:           DeterministicRuleUUID(rule.Collection, rule.Action, sid, rule.ConditionType, condKey),
			Collection:     rule.Collection,
			Action:         rule.Action,
			ConditionType:  rule.ConditionType,
			Condition:      normCond,
			UserOrGroupSID: sid,
			SourceRuleID:   rule.ID,
			CanonicalKey:   fullKey,
		}}, nil
	}

	expanded, err := expandTokens(strings.TrimSpace(rule.Condition.Path.Pattern), tokens, vars)
	if err != nil {
		return nil, err
	}

	out := make([]domain.CompiledRule, 0, len(expanded))
	seen := make(map[string]struct{}, len(expanded))
	for _, p := range expanded {
		normCond, condKey := CanonicalizeCondition(domain.RuleConditionPath, domain.RuleCondition{
			Path: &domain.RulePathCondition{Pattern: p},
		})
		fullKey := ruleKey(rule.Collection, rule.Action, sid, rule.ConditionType, condKey)
		if _, dup := seen[fullKey]; dup {
			continue
		}
		seen[fullKey] = struct{}{}
		out = append(out, domain.CompiledRule{
			UUID:           DeterministicRuleUUID(rule.Collection, rule.Action, sid, rule.ConditionType, condKey),
			Collection:     rule.Collection,
			Action:         rule.Action,
			ConditionType:  rule.ConditionType,
			Condition:      normCond,
			UserOrGroupSID: sid,
			SourceRuleID:   rule.ID,
			CanonicalKey:   fullKey,
		})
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

func resolveVarValues(name string, vars map[string][]string) ([]string, error) {
	if builtin, ok := domain.BuiltinVariables[name]; ok {
		return []string{builtin}, nil
	}
	values, ok := vars[name]
	if !ok || len(values) == 0 {
		return nil, &domain.UnknownVariableError{Name: name}
	}
	return values, nil
}

func expandTokens(pattern string, tokens []VarToken, vars map[string][]string) ([]string, error) {
	if len(tokens) == 0 {
		return []string{NormalizeWindowsPath(pattern)}, nil
	}

	segments := make([]string, 0, len(tokens)+1)
	tokenValues := make([][]string, len(tokens))
	pos := 0
	for i, tok := range tokens {
		segments = append(segments, pattern[pos:tok.Start])
		vals, err := resolveVarValues(tok.Name, vars)
		if err != nil {
			return nil, err
		}
		dedup := make([]string, 0, len(vals))
		seenVal := make(map[string]struct{}, len(vals))
		for _, v := range vals {
			trimmed := strings.TrimSpace(v)
			norm := strings.ToLower(NormalizeWindowsPath(trimmed))
			if _, exists := seenVal[norm]; exists {
				continue
			}
			seenVal[norm] = struct{}{}
			dedup = append(dedup, trimmed)
		}
		tokenValues[i] = dedup
		pos = tok.End
	}
	segments = append(segments, pattern[pos:])

	// Check before multiplying to avoid int overflow; intentionally conservative (before seenOut dedup).
	total := 1
	for _, vals := range tokenValues {
		if total > domain.MaxTemplateFanOut/len(vals) {
			return nil, templateErrorf("rule expands to more than %d rules (limit %d); narrow the pattern or split variables", domain.MaxTemplateFanOut, domain.MaxTemplateFanOut)
		}
		total *= len(vals)
	}

	// Second dedup handles distinct combinations collapsing to the same path (e.g. "a\"+"\b" vs "a"+"\b").
	results := make([]string, 0, total)
	seenOut := make(map[string]struct{}, total)
	chosen := make([]string, len(tokens))

	var build func(idx int)
	build = func(idx int) {
		if idx == len(tokens) {
			var b strings.Builder
			for i := range tokens {
				b.WriteString(segments[i])
				b.WriteString(chosen[i])
			}
			b.WriteString(segments[len(tokens)])
			out := NormalizeWindowsPath(b.String())
			norm := strings.ToLower(out)
			if _, exists := seenOut[norm]; exists {
				return
			}
			seenOut[norm] = struct{}{}
			results = append(results, out)
			return
		}
		for _, v := range tokenValues[idx] {
			chosen[idx] = v
			build(idx + 1)
		}
	}
	build(0)

	return results, nil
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

package compiler

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"server/internal/core/domain"
)

type VarToken struct {
	Name  string
	Start int
	End   int
}

var (
	varNameRegex = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	sidRegex     = regexp.MustCompile(`^S-1-\d+(-\d+)+$`)
	versionRegex = regexp.MustCompile(`^(\*|\d+\.\d+\.\d+\.\d+)$`)
	rawEnvRegex  = regexp.MustCompile(`%[A-Za-z0-9_()]+%`)
)

// Extra Windows env vars that do not map 1:1 from domain.BuiltinVariables.
var envSuggestions = func() map[string]string {
	suggestions := map[string]string{
		"%PROGRAMFILES(X86)%": "{{program_files}}",
		"%LOCALAPPDATA%":      "{{local_appdata}}",
		"%APPDATA%":           "{{appdata}}",
	}
	for name, expanded := range domain.BuiltinVariables {
		if strings.HasPrefix(expanded, "%") && strings.HasSuffix(expanded, "%") {
			suggestions[strings.ToUpper(expanded)] = "{{" + name + "}}"
		}
	}
	return suggestions
}()

func ExtractVarTokens(input string) ([]VarToken, error) {
	if match := rawEnvRegex.FindString(input); match != "" {
		if suggestion, ok := envSuggestions[strings.ToUpper(match)]; ok {
			return nil, templateErrorf("raw environment variable %s is not allowed; use %s instead", match, suggestion)
		}
		return nil, templateErrorf("raw environment variable %s is not allowed; use {{name}} syntax instead", match)
	}

	var tokens []VarToken
	i := 0
	for i < len(input) {
		if strings.HasPrefix(input[i:], "}}") {
			return nil, templateErrorf("unexpected closing braces '}}' at position %d", i)
		}
		if !strings.HasPrefix(input[i:], "{{") {
			i++
			continue
		}

		start := i
		rest := input[start+2:]
		closeIdx := strings.Index(rest, "}}")
		if closeIdx == -1 {
			return nil, templateErrorf("unclosed variable token '{{' at position %d", start)
		}
		if openIdx := strings.Index(rest[:closeIdx], "{{"); openIdx != -1 {
			return nil, templateErrorf("nested variable token is not allowed at position %d", start+2+openIdx)
		}

		name := rest[:closeIdx]
		if name == "" {
			return nil, templateErrorf("empty variable token '{{}}' at position %d", start)
		}
		if !varNameRegex.MatchString(name) {
			return nil, templateErrorf("invalid variable name %q: must match ^[a-z][a-z0-9_]*$", name)
		}

		end := start + 2 + closeIdx + 2
		tokens = append(tokens, VarToken{Name: name, Start: start, End: end})
		i = end
	}

	return tokens, nil
}

func ValidateVariableName(name string) error {
	if len(name) > domain.MaxVariableNameLen {
		return templateErrorf("variable name cannot exceed %d characters", domain.MaxVariableNameLen)
	}
	if !varNameRegex.MatchString(name) {
		return templateErrorf("invalid variable name %q: must match ^[a-z][a-z0-9_]*$", name)
	}
	if _, isBuiltin := domain.BuiltinVariables[name]; isBuiltin {
		return templateErrorf("variable name %q is reserved for a built-in variable", name)
	}
	return nil
}

func ValidateVariableValues(values []string) error {
	if len(values) == 0 {
		return templateErrorf("variable must have at least one value")
	}
	if len(values) > domain.MaxTemplateFanOut {
		return templateErrorf("variable cannot have more than %d values", domain.MaxTemplateFanOut)
	}
	for i, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			return templateErrorf("variable value at index %d cannot be empty", i)
		}
		if strings.ContainsRune(v, 0) {
			return templateErrorf("variable value at index %d cannot contain a NUL character", i)
		}
		if utf8.RuneCountInString(v) > domain.MaxVariableValueLen {
			return templateErrorf("variable value at index %d exceeds %d characters", i, domain.MaxVariableValueLen)
		}
		if strings.Contains(v, "{{") || strings.Contains(v, "}}") {
			return templateErrorf("variable value %q cannot contain nested {{...}} tokens", v)
		}
		if match := rawEnvRegex.FindString(v); match != "" {
			if suggestion, ok := envSuggestions[strings.ToUpper(match)]; ok {
				return templateErrorf("variable value %q cannot contain raw %s; reference %s in the rule pattern instead", v, match, suggestion)
			}
			return templateErrorf("variable value %q cannot contain raw %s", v, match)
		}
	}
	return nil
}

type ParsedRule struct {
	Rule          domain.Rule
	VariableNames []string
	tokens        []VarToken
}

func ParseRule(rule domain.Rule) (ParsedRule, error) {
	rule.Name = strings.TrimSpace(rule.Name)
	rule.UserOrGroupSID = strings.TrimSpace(rule.UserOrGroupSID)
	if rule.UserOrGroupSID == "" {
		rule.UserOrGroupSID = domain.DefaultRuleSID
	}
	if rule.Icon != nil {
		icon := *rule.Icon
		icon.Normalize()
		rule.Icon = &icon
	}
	if path := rule.Condition.Path; path != nil {
		rule.Condition.Path = &domain.RulePathCondition{Pattern: NormalizeWindowsPath(path.Pattern)}
	}
	rule, tokens, names, err := validateAndNormalizeRule(rule)
	if err != nil {
		return ParsedRule{}, err
	}
	return ParsedRule{Rule: rule, tokens: tokens, VariableNames: names}, nil
}

func validateAndNormalizeRule(rule domain.Rule) (domain.Rule, []VarToken, []string, error) {
	if strings.ContainsRune(rule.Name, 0) {
		return domain.Rule{}, nil, nil, templateErrorf("rule name cannot contain a NUL character")
	}
	if rule.Name == "" {
		return domain.Rule{}, nil, nil, templateErrorf("rule name is required")
	}
	if utf8.RuneCountInString(rule.Name) > domain.MaxRuleNameLen {
		return domain.Rule{}, nil, nil, templateErrorf("rule name exceeds %d characters", domain.MaxRuleNameLen)
	}
	if rule.Icon != nil {
		if err := rule.Icon.Validate(); err != nil {
			return domain.Rule{}, nil, nil, err
		}
	}

	switch rule.Collection {
	case domain.RuleCollectionExe, domain.RuleCollectionScript, domain.RuleCollectionMSI, domain.RuleCollectionAppx:
	default:
		return domain.Rule{}, nil, nil, templateErrorf("invalid collection %q", rule.Collection)
	}

	switch rule.Action {
	case domain.RuleActionAllow, domain.RuleActionDeny:
	default:
		return domain.Rule{}, nil, nil, templateErrorf("invalid action %q", rule.Action)
	}

	switch rule.ConditionType {
	case domain.RuleConditionPath, domain.RuleConditionPublisher, domain.RuleConditionHash:
	default:
		return domain.Rule{}, nil, nil, templateErrorf("invalid condition_type %q", rule.ConditionType)
	}

	if rule.Collection == domain.RuleCollectionAppx && rule.ConditionType != domain.RuleConditionPublisher {
		return domain.Rule{}, nil, nil, templateErrorf("appx rules support only publisher conditions")
	}

	sid := rule.UserOrGroupSID
	if len(sid) > domain.MaxRuleSIDLen {
		return domain.Rule{}, nil, nil, templateErrorf("user_or_group_sid exceeds %d characters", domain.MaxRuleSIDLen)
	}
	if !sidRegex.MatchString(sid) {
		return domain.Rule{}, nil, nil, templateErrorf("invalid user_or_group_sid %q", sid)
	}

	switch rule.ConditionType {
	case domain.RuleConditionPath:
		if rule.Condition.Path == nil || rule.Condition.Publisher != nil || rule.Condition.Hash != nil {
			return domain.Rule{}, nil, nil, templateErrorf("condition must contain only path for condition_type=path")
		}
		pattern := rule.Condition.Path.Pattern
		if pattern == "" {
			return domain.Rule{}, nil, nil, templateErrorf("path pattern is required")
		}
		if strings.ContainsRune(pattern, 0) {
			return domain.Rule{}, nil, nil, templateErrorf("path pattern cannot contain a NUL character")
		}
		tokens, err := ExtractVarTokens(pattern)
		if err != nil {
			return domain.Rule{}, nil, nil, err
		}
		var userRefs []string
		seen := make(map[string]struct{}, len(tokens))
		for _, tok := range tokens {
			if _, isBuiltin := domain.BuiltinVariables[tok.Name]; isBuiltin {
				continue
			}
			if _, dup := seen[tok.Name]; dup {
				continue
			}
			seen[tok.Name] = struct{}{}
			userRefs = append(userRefs, tok.Name)
		}
		slices.Sort(userRefs)
		return rule, tokens, userRefs, nil

	case domain.RuleConditionPublisher:
		if rule.Condition.Publisher == nil || rule.Condition.Path != nil || rule.Condition.Hash != nil {
			return domain.Rule{}, nil, nil, templateErrorf("condition must contain only publisher for condition_type=publisher")
		}
		pub := rule.Condition.Publisher
		if strings.ContainsRune(pub.Publisher, 0) || strings.ContainsRune(pub.Product, 0) || strings.ContainsRune(pub.Binary, 0) {
			return domain.Rule{}, nil, nil, templateErrorf("publisher condition cannot contain a NUL character")
		}
		publisher := strings.TrimSpace(pub.Publisher)
		product := strings.TrimSpace(pub.Product)
		binary := strings.TrimSpace(pub.Binary)
		if publisher == "" {
			return domain.Rule{}, nil, nil, templateErrorf("publisher name is required")
		}
		if product == "" {
			return domain.Rule{}, nil, nil, templateErrorf("publisher product is required")
		}
		if binary == "" {
			return domain.Rule{}, nil, nil, templateErrorf("publisher binary is required")
		}
		minV := strings.TrimSpace(pub.MinVersion)
		if minV != "" && !versionRegex.MatchString(minV) {
			return domain.Rule{}, nil, nil, templateErrorf("invalid min_version %q: expected a.b.c.d or *", minV)
		}
		if minV == "" {
			minV = "0.0.0.0"
		}
		maxV := strings.TrimSpace(pub.MaxVersion)
		if maxV != "" && !versionRegex.MatchString(maxV) {
			return domain.Rule{}, nil, nil, templateErrorf("invalid max_version %q: expected a.b.c.d or *", maxV)
		}
		if maxV == "" {
			maxV = "*"
		}
		// Uppercase fields match Windows AppLocker XML exports; empty bounds become 0.0.0.0..*.
		rule.Condition.Publisher = &domain.RulePublisherCondition{
			Publisher:  strings.ToUpper(publisher),
			Product:    strings.ToUpper(product),
			Binary:     strings.ToUpper(binary),
			MinVersion: minV,
			MaxVersion: maxV,
		}

	case domain.RuleConditionHash:
		if rule.Condition.Hash == nil || rule.Condition.Path != nil || rule.Condition.Publisher != nil {
			return domain.Rule{}, nil, nil, templateErrorf("condition must contain only hash for condition_type=hash")
		}
		h := rule.Condition.Hash
		if !strings.EqualFold(strings.TrimSpace(h.Algorithm), "SHA256") {
			return domain.Rule{}, nil, nil, templateErrorf("hash algorithm must be SHA256")
		}
		rawHash := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(h.Hash), "0x"), "0X")
		if len(rawHash) != 64 {
			return domain.Rule{}, nil, nil, templateErrorf("SHA256 hash must be exactly 64 hex characters")
		}
		for _, ch := range rawHash {
			isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
			if !isHex {
				return domain.Rule{}, nil, nil, templateErrorf("hash value must contain only hex digits")
			}
		}
		fileName := strings.TrimSpace(h.FileName)
		if fileName == "" {
			return domain.Rule{}, nil, nil, templateErrorf("hash file_name is required")
		}
		if strings.ContainsRune(fileName, 0) {
			return domain.Rule{}, nil, nil, templateErrorf("hash file_name cannot contain a NUL character")
		}
		if h.FileLength < 0 {
			return domain.Rule{}, nil, nil, templateErrorf("hash file_length cannot be negative")
		}
		// AppLocker XML expects Data as "0x" + uppercase SHA256 hex.
		rule.Condition.Hash = &domain.RuleHashCondition{
			Algorithm:  "SHA256",
			Hash:       "0x" + strings.ToUpper(rawHash),
			FileName:   fileName,
			FileLength: h.FileLength,
		}
	}

	return rule, nil, nil, nil
}

package compiler_test

import (
	"fmt"
	"strings"
	"testing"

	"server/internal/core/domain"
	"server/internal/features/rules/compiler"
)

const (
	validSHA256Lower = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	validSHA256Upper = "0xE3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855"
)

func pathRule(id int64, name string, collection domain.RuleCollection, action domain.RuleAction, pattern string) domain.Rule {
	return domain.Rule{
		ID:             id,
		Name:           name,
		IsActive:       true,
		Collection:     collection,
		Action:         action,
		ConditionType:  domain.RuleConditionPath,
		UserOrGroupSID: domain.DefaultRuleSID,
		Condition: domain.RuleCondition{
			Path: &domain.RulePathCondition{Pattern: pattern},
		},
	}
}

func TestValidateVariableName(t *testing.T) {
	t.Run("Should accept valid snake_case names", func(t *testing.T) {
		for _, name := range []string{"a", "chrome_paths", "game_dir_2"} {
			if err := compiler.ValidateVariableName(name); err != nil {
				t.Errorf("ValidateVariableName(%q) unexpected error: %v", name, err)
			}
		}
	})

	t.Run("Should reject invalid names", func(t *testing.T) {
		for _, name := range []string{"", "Upper", "1var", "bad-name", "_private", "has space"} {
			if err := compiler.ValidateVariableName(name); err == nil {
				t.Errorf("ValidateVariableName(%q) expected error, got nil", name)
			}
		}
	})

	t.Run("Should forbid shadowing built-in variables", func(t *testing.T) {
		for _, builtin := range domain.BuiltinVariableOrder {
			if err := compiler.ValidateVariableName(builtin); err == nil {
				t.Errorf("ValidateVariableName(%q) should forbid shadowing built-in", builtin)
			}
		}
	})
}

func TestValidateVariableValues(t *testing.T) {
	t.Run("Should accept plain non-empty values", func(t *testing.T) {
		if err := compiler.ValidateVariableValues([]string{`Google\Chrome`, `BraveSoftware\Brave-Browser`}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Should accept values at both limits", func(t *testing.T) {
		values := make([]string, domain.MaxTemplateFanOut)
		for i := range values {
			values[i] = strings.Repeat("П", 512)
		}
		if err := compiler.ValidateVariableValues(values); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	tooMany := make([]string, domain.MaxTemplateFanOut+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("path_%d", i)
	}
	invalid := []struct {
		name   string
		values []string
	}{
		{"empty slice", nil},
		{"empty string", []string{""}},
		{"whitespace only", []string{"   "}},
		{"nested variable", []string{`{{other}}\bin`}},
		{"stray braces", []string{`bin}}`}},
		{"raw percent env", []string{`%WINDIR%\foo`}},
		{"NUL character", []string{"a\x00b"}},
		{"value over character limit", []string{strings.Repeat("П", 513)}},
		{"too many values", tooMany},
	}
	for _, tc := range invalid {
		t.Run("Should reject "+tc.name, func(t *testing.T) {
			if err := compiler.ValidateVariableValues(tc.values); err == nil {
				t.Fatalf("expected error for %v, got nil", tc.values)
			}
		})
	}
}

func TestParseRule(t *testing.T) {
	t.Run("Should return only unique user variable names for valid rule", func(t *testing.T) {
		rule := pathRule(1, "Block browsers", domain.RuleCollectionExe, domain.RuleActionDeny, `{{local_appdata}}\{{browser}}\{{browser}}.exe`)
		rule.Icon = &domain.Icon{Collection: domain.IconCollectionLogos, Name: "chrome"}

		parsed, err := compiler.ParseRule(rule)
		refs := parsed.VariableNames
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(refs) != 1 || refs[0] != "browser" {
			t.Fatalf("got refs %v, want [browser]", refs)
		}
	})

	t.Run("Should count rule name length in runes not bytes", func(t *testing.T) {
		cyrillic100 := strings.Repeat("П", 100)
		rule := pathRule(1, cyrillic100, domain.RuleCollectionExe, domain.RuleActionDeny, `{{windir}}\a.exe`)
		if _, err := compiler.ParseRule(rule); err != nil {
			t.Fatalf("100 Cyrillic runes should be valid, got error: %v", err)
		}
		cyrillic129 := strings.Repeat("П", 129)
		rule.Name = cyrillic129
		if _, err := compiler.ParseRule(rule); err == nil {
			t.Fatal("129 Cyrillic runes should be rejected")
		}
	})

	t.Run("Should allow all valid collection and condition combinations except appx non-publisher", func(t *testing.T) {
		pub := domain.RuleCondition{Publisher: &domain.RulePublisherCondition{
			Publisher: "O=EXAMPLE CORP, C=US",
			Product:   "*",
			Binary:    "*",
		}}
		path := domain.RuleCondition{Path: &domain.RulePathCondition{Pattern: `{{windir}}\*`}}
		hash := domain.RuleCondition{Hash: &domain.RuleHashCondition{
			Algorithm:  "SHA256",
			Hash:       validSHA256Upper,
			FileName:   "app.exe",
			FileLength: 100,
		}}

		for _, col := range []domain.RuleCollection{domain.RuleCollectionExe, domain.RuleCollectionScript, domain.RuleCollectionMSI} {
			for _, tc := range []struct {
				condType domain.RuleConditionType
				cond     domain.RuleCondition
			}{
				{domain.RuleConditionPath, path},
				{domain.RuleConditionPublisher, pub},
				{domain.RuleConditionHash, hash},
			} {
				r := domain.Rule{
					Name:           "Valid",
					Collection:     col,
					Action:         domain.RuleActionDeny,
					ConditionType:  tc.condType,
					Condition:      tc.cond,
					UserOrGroupSID: domain.DefaultRuleSID,
				}
				if _, err := compiler.ParseRule(r); err != nil {
					t.Errorf("%s/%s should be valid, got error: %v", col, tc.condType, err)
				}
			}
		}

		for _, tc := range []struct {
			condType domain.RuleConditionType
			cond     domain.RuleCondition
			wantOK   bool
		}{
			{domain.RuleConditionPath, path, false},
			{domain.RuleConditionHash, hash, false},
			{domain.RuleConditionPublisher, pub, true},
		} {
			r := domain.Rule{
				Name:           "Appx rule",
				Collection:     domain.RuleCollectionAppx,
				Action:         domain.RuleActionDeny,
				ConditionType:  tc.condType,
				Condition:      tc.cond,
				UserOrGroupSID: domain.DefaultRuleSID,
			}
			_, err := compiler.ParseRule(r)
			if tc.wantOK && err != nil {
				t.Errorf("appx/%s unexpected error: %v", tc.condType, err)
			}
			if !tc.wantOK && err == nil {
				t.Errorf("appx/%s should be rejected", tc.condType)
			}
		}
	})

	rawEnvCases := []struct {
		pattern string
		hint    string
	}{
		{`%LOCALAPPDATA%\Google\Chrome.exe`, "{{local_appdata}}"},
		{`%APPDATA%\App\app.exe`, "{{appdata}}"},
		{`%WINDIR%\System32\cmd.exe`, "{{windir}}"},
		{`%SYSTEM32%\cmd.exe`, "{{system32}}"},
		{`%PROGRAMFILES%\App\app.exe`, "{{program_files}}"},
		{`%PROGRAMFILES(X86)%\App\app.exe`, "{{program_files}}"},
		{`%OSDRIVE%\Tools\app.exe`, "{{os_drive}}"},
		{`%REMOVABLE%\app.exe`, "{{removable}}"},
		{`%HOT%\app.exe`, "{{hot}}"},
		{`%CUSTOM_ENV%\app.exe`, "{{"},
	}
	for _, tc := range rawEnvCases {
		t.Run("Should reject raw env "+tc.pattern+" with suggestion", func(t *testing.T) {
			_, err := compiler.ParseRule(pathRule(1, "Raw", domain.RuleCollectionExe, domain.RuleActionDeny, tc.pattern))
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.pattern)
			}
			if !strings.Contains(err.Error(), tc.hint) {
				t.Errorf("error %q should suggest %q", err.Error(), tc.hint)
			}
		})
	}

	malformedPatterns := []string{
		`{{unclosed`,
		`stray}}`,
		`{{}}`,
		`{{outer{{inner}}}}`,
		`{{Upper}}`,
		`{{1abc}}`,
		`{{bad-name}}`,
		`{{has space}}`,
		`{{_leading_underscore}}`,
	}
	for _, pattern := range malformedPatterns {
		t.Run("Should reject malformed pattern "+pattern, func(t *testing.T) {
			_, err := compiler.ParseRule(pathRule(1, "Bad", domain.RuleCollectionExe, domain.RuleActionDeny, pattern))
			if err == nil {
				t.Fatalf("expected error for %q, got nil", pattern)
			}
		})
	}

	t.Run("Should reject short hash, bad publisher version, mismatched payload, and invalid SID", func(t *testing.T) {
		mismatch := domain.Rule{
			Name:           "Bad",
			Collection:     domain.RuleCollectionExe,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionPath,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Hash: &domain.RuleHashCondition{Algorithm: "SHA256", Hash: validSHA256Upper, FileName: "a.exe", FileLength: 1},
			},
		}
		if _, err := compiler.ParseRule(mismatch); err == nil {
			t.Error("expected error for mismatched condition payload")
		}

		shortHash := domain.Rule{
			Name:           "Short hash",
			Collection:     domain.RuleCollectionExe,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionHash,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Hash: &domain.RuleHashCondition{Algorithm: "SHA256", Hash: "0xAA", FileName: "a.exe", FileLength: 10},
			},
		}
		if _, err := compiler.ParseRule(shortHash); err == nil {
			t.Error("expected error for short SHA256 hash")
		}

		badVer := domain.Rule{
			Name:           "Bad ver",
			Collection:     domain.RuleCollectionAppx,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionPublisher,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Publisher: &domain.RulePublisherCondition{Publisher: "O=ACME", Product: "*", Binary: "*", MinVersion: "abc"},
			},
		}
		if _, err := compiler.ParseRule(badVer); err == nil {
			t.Error("expected error for invalid publisher min_version")
		}

		badSID := pathRule(1, "Bad SID", domain.RuleCollectionExe, domain.RuleActionDeny, `{{windir}}\a.exe`)
		badSID.UserOrGroupSID = "not-a-sid"
		if _, err := compiler.ParseRule(badSID); err == nil {
			t.Error("expected error for invalid SID")
		}

		longSID := pathRule(1, "Long SID", domain.RuleCollectionExe, domain.RuleActionDeny, `{{windir}}\a.exe`)
		longSID.UserOrGroupSID = "S-1-5-21-" + strings.Repeat("1234567890-", 6) + "1"
		if _, err := compiler.ParseRule(longSID); err == nil {
			t.Error("expected error for SID exceeding 64 characters")
		}
	})
}

func TestCompileRule(t *testing.T) {
	t.Run("Should expand built-in and cartesian user variables without duplicates", func(t *testing.T) {
		rule := pathRule(1, "Apps", domain.RuleCollectionExe, domain.RuleActionDeny, `{{drive}}\Apps\{{app}}`)
		compiled, err := compiler.CompileRule(rule, map[string][]string{
			"drive": {`C:\`, "D:"},
			"app":   {"a.exe", "a.exe", "A.EXE", "b.exe"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{
			`C:\Apps\a.exe`,
			`C:\Apps\b.exe`,
			`D:\Apps\a.exe`,
			`D:\Apps\b.exe`,
		}
		if len(compiled) != len(want) {
			t.Fatalf("got %d compiled rules, want %d: %+v", len(compiled), len(want), compiled)
		}
		for i, wantPattern := range want {
			if compiled[i].Condition.Path.Pattern != wantPattern {
				t.Errorf("compiled[%d] pattern = %q, want %q", i, compiled[i].Condition.Path.Pattern, wantPattern)
			}
		}
	})

	t.Run("Should ignore user overrides attempting to shadow built-in variables", func(t *testing.T) {
		rule := pathRule(1, "Chrome", domain.RuleCollectionExe, domain.RuleActionDeny, `{{local_appdata}}\Google\Chrome.exe`)
		compiled, err := compiler.CompileRule(rule, map[string][]string{
			"local_appdata": {`C:\Hacked`},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := compiled[0].Condition.Path.Pattern; got != `%OSDRIVE%\Users\*\AppData\Local\Google\Chrome.exe` {
			t.Fatalf("built-in was shadowed: got %q", got)
		}
	})

	t.Run("Should fail with variable name when a referenced variable is missing", func(t *testing.T) {
		rule := pathRule(1, "Missing", domain.RuleCollectionExe, domain.RuleActionDeny, `{{missing_var}}\a.exe`)
		_, err := compiler.CompileRule(rule, nil)
		if err == nil || !strings.Contains(err.Error(), "missing_var") {
			t.Fatalf("expected error naming missing_var, got %v", err)
		}
	})

	t.Run("Should enforce template fan-out cap at exactly MaxTemplateFanOut", func(t *testing.T) {
		v8 := make([]string, 8)
		v9 := make([]string, 9)
		v10 := make([]string, 10)
		for i := range v8 {
			v8[i] = fmt.Sprintf("a%d", i)
		}
		for i := range v9 {
			v9[i] = fmt.Sprintf("b%d", i)
		}
		for i := range v10 {
			v10[i] = fmt.Sprintf("c%d", i)
		}

		got, err := compiler.CompileRule(
			pathRule(1, "Max", domain.RuleCollectionExe, domain.RuleActionDeny, `{{x}}\{{y}}.exe`),
			map[string][]string{"x": v8, "y": v8},
		)
		if err != nil {
			t.Fatalf("64 fan-out should succeed: %v", err)
		}
		if len(got) != domain.MaxTemplateFanOut {
			t.Fatalf("got %d, want %d", len(got), domain.MaxTemplateFanOut)
		}

		if _, err := compiler.CompileRule(
			pathRule(2, "Over", domain.RuleCollectionExe, domain.RuleActionDeny, `{{x}}\{{y}}.exe`),
			map[string][]string{"x": v8, "y": v9},
		); err == nil {
			t.Fatal("72 fan-out should fail")
		}

		if _, err := compiler.CompileRule(
			pathRule(3, "Explosion", domain.RuleCollectionExe, domain.RuleActionDeny, `{{x}}\{{y}}\{{z}}.exe`),
			map[string][]string{"x": v10, "y": v10, "z": v10},
		); err == nil {
			t.Fatal("1000 fan-out should fail")
		}
	})
}

func TestCompilePolicy(t *testing.T) {
	t.Run("Should omit disabled rules, preserve distinct SID/action/collection, and stay deterministic", func(t *testing.T) {
		rChrome1 := pathRule(1, "Chrome A", domain.RuleCollectionExe, domain.RuleActionDeny, `{{program_files}}\{{target}}\chrome.exe`)
		rChrome2 := pathRule(2, "Chrome B", domain.RuleCollectionExe, domain.RuleActionDeny, `{{program_files}}//Google/CHROME.EXE`)
		rDisabled := pathRule(3, "Disabled", domain.RuleCollectionExe, domain.RuleActionDeny, `{{missing}}\x.exe`)
		rDisabled.IsActive = false
		rAllowChrome := pathRule(4, "Allow Chrome", domain.RuleCollectionExe, domain.RuleActionAllow, `{{program_files}}\Google\chrome.exe`)
		rScriptChrome := pathRule(5, "Script Chrome", domain.RuleCollectionScript, domain.RuleActionDeny, `{{program_files}}\Google\chrome.exe`)
		rOtherSID := pathRule(6, "Users SID", domain.RuleCollectionExe, domain.RuleActionDeny, `{{program_files}}\Google\chrome.exe`)
		rOtherSID.UserOrGroupSID = "S-1-5-32-545"

		vars := map[string][]string{"target": {"Google"}}

		outA, err := compiler.CompilePolicy(
			[]domain.Rule{rScriptChrome, rChrome1, rDisabled, rOtherSID, rAllowChrome, rChrome2},
			vars,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		outB, err := compiler.CompilePolicy(
			[]domain.Rule{rChrome2, rAllowChrome, rOtherSID, rScriptChrome, rChrome1},
			vars,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Expect 4 distinct compiled rules:
		// 1) exe deny S-1-1-0 (rChrome1 + rChrome2 merged after expansion + slash collapse)
		// 2) exe deny S-1-5-32-545 (different SID)
		// 3) exe allow S-1-1-0 (different action)
		// 4) script deny S-1-1-0 (different collection)
		if len(outA) != 4 {
			t.Fatalf("got %d compiled rules, want 4: %+v", len(outA), outA)
		}
		seenUUIDs := map[string]bool{}
		for i := range outA {
			if outA[i].UUID != outB[i].UUID {
				t.Fatalf("order or UUID not deterministic at %d: %s vs %s", i, outA[i].UUID, outB[i].UUID)
			}
			if seenUUIDs[outA[i].UUID.String()] {
				t.Fatalf("duplicate UUID found: %s", outA[i].UUID)
			}
			seenUUIDs[outA[i].UUID.String()] = true
		}

		foundGoogle := false
		for _, cr := range outA {
			if cr.Collection == domain.RuleCollectionExe && cr.Action == domain.RuleActionDeny && cr.UserOrGroupSID == domain.DefaultRuleSID {
				if got := cr.Condition.Path.Pattern; got != `%PROGRAMFILES%\Google\chrome.exe` {
					t.Fatalf("unexpected expanded pattern: got %q", got)
				}
				foundGoogle = true
			}
		}
		if !foundGoogle {
			t.Fatal("expected compiled exe deny rule for Google\\chrome.exe")
		}
	})

	t.Run("Should preserve leading UNC prefix while collapsing inner double slashes", func(t *testing.T) {
		r1 := pathRule(1, "UNC", domain.RuleCollectionExe, domain.RuleActionDeny, `\\server\\share//app.exe`)
		out, err := compiler.CompilePolicy([]domain.Rule{r1}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := out[0].Condition.Path.Pattern; got != `\\server\share\app.exe` {
			t.Fatalf("got %q, want %q", got, `\\server\share\app.exe`)
		}
	})

	t.Run("Should normalize and deduplicate equivalent hash and publisher rules without delimiter collision", func(t *testing.T) {
		hashA := domain.Rule{
			ID:             1,
			Name:           "Hash A",
			IsActive:       true,
			Collection:     domain.RuleCollectionExe,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionHash,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Hash: &domain.RuleHashCondition{Algorithm: "sha256", Hash: validSHA256Lower, FileName: "Tool.EXE", FileLength: 42},
			},
		}
		hashB := domain.Rule{
			ID:             2,
			Name:           "Hash B",
			IsActive:       true,
			Collection:     domain.RuleCollectionExe,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionHash,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Hash: &domain.RuleHashCondition{Algorithm: "SHA256", Hash: validSHA256Upper, FileName: "tool.exe", FileLength: 42},
			},
		}
		pubA := domain.Rule{
			ID:             3,
			Name:           "Pub A",
			IsActive:       true,
			Collection:     domain.RuleCollectionAppx,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionPublisher,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Publisher: &domain.RulePublisherCondition{Publisher: "o=acme|b", Product: "c", Binary: "app.exe"},
			},
		}
		pubB := domain.Rule{
			ID:             4,
			Name:           "Pub B",
			IsActive:       true,
			Collection:     domain.RuleCollectionAppx,
			Action:         domain.RuleActionDeny,
			ConditionType:  domain.RuleConditionPublisher,
			UserOrGroupSID: domain.DefaultRuleSID,
			Condition: domain.RuleCondition{
				Publisher: &domain.RulePublisherCondition{Publisher: "O=ACME", Product: "B|C", Binary: "APP.EXE"},
			},
		}

		out, err := compiler.CompilePolicy([]domain.Rule{hashA, hashB, pubA, pubB}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(out) != 3 {
			t.Fatalf("got %d rules, want 3 (1 deduped hash + 2 distinct pipe-safe publishers): %+v", len(out), out)
		}
		for _, cr := range out {
			if cr.ConditionType == domain.RuleConditionHash && cr.Condition.Hash.Hash != validSHA256Upper {
				t.Errorf("expected normalized hash %s, got %q", validSHA256Upper, cr.Condition.Hash.Hash)
			}
			if cr.ConditionType == domain.RuleConditionPublisher {
				p := cr.Condition.Publisher
				if p.MinVersion != "0.0.0.0" || p.MaxVersion != "*" {
					t.Errorf("unexpected default publisher versions: %+v", p)
				}
			}
		}
	})

	t.Run("Should enforce MaxDeviceRules cap after deduplication", func(t *testing.T) {
		rules := make([]domain.Rule, 0, domain.MaxDeviceRules+5)
		for i := range domain.MaxDeviceRules {
			rules = append(rules, pathRule(int64(i+1), fmt.Sprintf("R%d", i), domain.RuleCollectionExe, domain.RuleActionDeny, fmt.Sprintf(`C:\Apps\app%d.exe`, i)))
		}
		for i := range 5 {
			rules = append(rules, rules[i])
		}

		got, err := compiler.CompilePolicy(rules, nil)
		if err != nil {
			t.Fatalf("2000 deduplicated rules should succeed: %v", err)
		}
		if len(got) != domain.MaxDeviceRules {
			t.Fatalf("got %d, want %d", len(got), domain.MaxDeviceRules)
		}

		rules = append(rules, pathRule(99999, "Overflow", domain.RuleCollectionExe, domain.RuleActionDeny, `C:\Apps\overflow.exe`))
		if _, err := compiler.CompilePolicy(rules, nil); err == nil {
			t.Fatal("2001 deduplicated rules should fail")
		}
	})
}

func TestRepeatedVariableChoice(t *testing.T) {
	rule := pathRule(1, "Apps", domain.RuleCollectionExe, domain.RuleActionDeny, ` C:/{{app}}/{{app}}.exe `)
	apps := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}
	got, err := compiler.CompileRule(rule, map[string][]string{"app": apps})
	if err != nil || len(got) != len(apps) {
		t.Fatalf("expected one path per app, got %v, %v", got, err)
	}
	for i, app := range apps {
		if path := got[i].Condition.Path.Pattern; path != `C:\`+app+`\`+app+".exe" {
			t.Fatalf("unexpected path %q", path)
		}
	}
	if rule.Condition.Path.Pattern != ` C:/{{app}}/{{app}}.exe ` {
		t.Fatal("input path was mutated")
	}
	rule.Condition.Path.Pattern = `{{app}}/{{os}}/{{app}}.exe`
	got, err = compiler.CompileRule(rule, map[string][]string{"app": {"A", "B"}, "os": {"x", "y"}})
	if err != nil || len(got) != 4 || got[1].Condition.Path.Pattern != `A\y\A.exe` || got[2].Condition.Path.Pattern != `B\x\B.exe` {
		t.Fatalf("unexpected Cartesian product: %v, %v", got, err)
	}
}

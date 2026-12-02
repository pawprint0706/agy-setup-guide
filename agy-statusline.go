package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type StatusLineData struct {
	Agent *struct {
		Name string `json:"name"`
	} `json:"agent"`
	ContextWindow struct {
		TotalInputTokens  int `json:"total_input_tokens"`
		TotalOutputTokens int `json:"total_output_tokens"`
		ContextWindowSize int `json:"context_window_size"`
		CurrentUsage      *struct {
			InputTokens              int `json:"input_tokens"`
			OutputTokens             int `json:"output_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		} `json:"current_usage"`
		UsedPercentage      *float64 `json:"used_percentage"`
		RemainingPercentage *float64 `json:"remaining_percentage"`
	} `json:"context_window"`
	CycleMode string `json:"cycle_mode"`
	Model     struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		Effort      string `json:"effort"`
	} `json:"model"`
	Quota     map[string]QuotaBucket `json:"quota"`
	Subagents []struct {
		Name   string `json:"name"`
		Role   string `json:"role"`
		Status string `json:"status"`
	} `json:"subagents"`
	TaskCount     int `json:"task_count"`
	TerminalWidth int `json:"terminal_width"`
	Vim           *struct {
		Mode string `json:"mode"`
	} `json:"vim"`
}

type QuotaBucket struct {
	RemainingFraction *float64 `json:"remaining_fraction"`
	RemainingAmount   *int64   `json:"remaining_amount"`
	ResetTime         *string  `json:"reset_time"`
	ResetInSeconds    *int64   `json:"reset_in_seconds"`
	Disabled          bool     `json:"disabled"`
}

var (
	effortSuffixRe = regexp.MustCompile(`(?i)\s*\((low|medium|high|xhigh|max)\)\s*$`)
	ansiRe         = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

const (
	dimStart = "\x1b[2m"
	reset    = "\x1b[0m"
)

func dim(s string) string {
	return dimStart + s + reset
}

func formatEffort(e string) string {
	switch strings.ToLower(strings.TrimSpace(e)) {
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "XHigh"
	case "max":
		return "Max"
	default:
		if len(e) == 0 {
			return ""
		}
		return strings.ToUpper(e[:1]) + strings.ToLower(e[1:])
	}
}

func renderModeLabel(mode string) string {
	switch mode {
	case "plan":
		return "\x1b[36mplan\x1b[0m"
	case "auto":
		return "\x1b[33mauto\x1b[0m"
	case "accept-edits":
		return "\x1b[32maccept-edits\x1b[0m"
	case "best-of-n":
		return "\x1b[35mbest-of-n\x1b[0m"
	default:
		return dim(mode)
	}
}

func renderModelWithBadge(data *StatusLineData) string {
	name := strings.TrimSpace(data.Model.DisplayName)
	if name == "" {
		name = strings.TrimSpace(data.Model.ID)
	}
	if name == "" {
		return ""
	}
	baseName := effortSuffixRe.ReplaceAllString(name, "")
	effort := formatEffort(data.Model.Effort)
	if effort == "" {
		if m := effortSuffixRe.FindStringSubmatch(name); len(m) > 1 {
			effort = formatEffort(m[1])
		}
	}

	var modelStr string
	if effort != "" {
		modelStr = dim(baseName + " · " + effort)
	} else {
		modelStr = dim(baseName)
	}

	if data.Agent != nil && strings.TrimSpace(data.Agent.Name) != "" {
		return dim(fmt.Sprintf("%s (%s)  /agents", strings.TrimSpace(data.Agent.Name), stripANSI(modelStr)))
	}
	return modelStr
}

func computeContextPercent(data *StatusLineData) int {
	if data.ContextWindow.UsedPercentage != nil {
		pct := int(math.Round(*data.ContextWindow.UsedPercentage))
		if pct < 0 {
			return 0
		}
		if pct > 100 {
			return 100
		}
		return pct
	}
	if data.ContextWindow.RemainingPercentage != nil {
		pct := int(math.Round(100.0 - *data.ContextWindow.RemainingPercentage))
		if pct < 0 {
			return 0
		}
		if pct > 100 {
			return 100
		}
		return pct
	}
	if data.ContextWindow.ContextWindowSize > 0 {
		used := 0
		if data.ContextWindow.CurrentUsage != nil {
			u := data.ContextWindow.CurrentUsage
			used = u.InputTokens + u.OutputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
		}
		if used == 0 {
			used = data.ContextWindow.TotalInputTokens + data.ContextWindow.TotalOutputTokens
		}
		pct := int(math.Round(float64(used) * 100.0 / float64(data.ContextWindow.ContextWindowSize)))
		if pct < 0 {
			return 0
		}
		if pct > 100 {
			return 100
		}
		return pct
	}
	return 0
}

func bucketUsedPercent(b QuotaBucket) (int, bool) {
	if b.Disabled || b.RemainingFraction == nil {
		return 0, false
	}
	used := (1.0 - *b.RemainingFraction) * 100.0
	pct := int(math.Round(used))
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, true
}

func firstValidPercent(quota map[string]QuotaBucket, keys []string) (int, bool) {
	for _, k := range keys {
		if b, ok := quota[k]; ok {
			if pct, valid := bucketUsedPercent(b); valid {
				return pct, true
			}
		}
	}
	return 0, false
}

func formatGroupPlan(quota map[string]QuotaBucket, fiveHourKey, weeklyKey string) (string, bool) {
	p5, v5 := 0, false
	if b5, ok := quota[fiveHourKey]; ok {
		p5, v5 = bucketUsedPercent(b5)
	}

	pw, vw := 0, false
	if bw, ok := quota[weeklyKey]; ok {
		pw, vw = bucketUsedPercent(bw)
	}

	if v5 && vw {
		return fmt.Sprintf("Plan 5h %d%% Wk %d%%", p5, pw), true
	}
	if v5 {
		return fmt.Sprintf("Plan 5h %d%%", p5), true
	}
	if vw {
		return fmt.Sprintf("Plan Wk %d%%", pw), true
	}
	return "", false
}

func formatCodenamePlan(quota map[string]QuotaBucket, codename string) (string, bool) {
	var fiveHourKeys, weeklyKeys, otherKeys []string
	for k := range quota {
		lk := strings.ToLower(k)
		if !strings.Contains(lk, codename) {
			continue
		}
		if strings.Contains(lk, "5h") {
			fiveHourKeys = append(fiveHourKeys, k)
		} else if strings.Contains(lk, "weekly") || strings.Contains(lk, "7d") {
			weeklyKeys = append(weeklyKeys, k)
		} else {
			otherKeys = append(otherKeys, k)
		}
	}
	sort.Strings(fiveHourKeys)
	sort.Strings(weeklyKeys)
	sort.Strings(otherKeys)

	p5, v5 := firstValidPercent(quota, fiveHourKeys)
	pw, vw := firstValidPercent(quota, weeklyKeys)

	if v5 && vw {
		return fmt.Sprintf("Plan 5h %d%% Wk %d%%", p5, pw), true
	}
	if v5 {
		return fmt.Sprintf("Plan 5h %d%%", p5), true
	}
	if vw {
		return fmt.Sprintf("Plan Wk %d%%", pw), true
	}
	if po, vo := firstValidPercent(quota, otherKeys); vo {
		return fmt.Sprintf("Plan %d%%", po), true
	}
	return "", false
}

func isThirdPartyModel(modelKey string) bool {
	for _, kw := range []string{"claude", "gpt", "sonnet", "opus", "haiku", "codex", "o1-", "o3-", "o4-"} {
		if strings.Contains(modelKey, kw) {
			return true
		}
	}
	return false
}

func renderPlanUsage(data *StatusLineData) string {
	if len(data.Quota) == 0 {
		return dim("Plan --%")
	}

	modelKey := strings.ToLower(data.Model.ID + " " + data.Model.DisplayName)

	// 1. 모델 전용 버킷이 활성화된 경우 우선 매핑 (예: argon/carbon/neon/hydrogen 전용 버킷)
	for _, codename := range []string{"argon", "carbon", "neon", "hydrogen"} {
		if strings.Contains(modelKey, codename) {
			if label, ok := formatCodenamePlan(data.Quota, codename); ok {
				return dim(label)
			}
		}
	}

	// 2. Claude / GPT 등 서드파티(3p) 모델 -> 3p-5h / 3p-weekly 병행 표시
	if isThirdPartyModel(modelKey) {
		if label, ok := formatGroupPlan(data.Quota, "3p-5h", "3p-weekly"); ok {
			return dim(label)
		}
	}

	// 3. Gemini 계열 모델 (Hydrogen, Neon, Carbon 등 통합 풀) -> gemini-5h / gemini-weekly 병행 표시
	if strings.Contains(modelKey, "gemini") {
		if label, ok := formatGroupPlan(data.Quota, "gemini-5h", "gemini-weekly"); ok {
			return dim(label)
		}
	}

	// 4. Fallback: 통합 버킷 우선, 이후 활성 버킷 중 첫 번째
	if label, ok := formatGroupPlan(data.Quota, "gemini-5h", "gemini-weekly"); ok {
		return dim(label)
	}
	if label, ok := formatGroupPlan(data.Quota, "3p-5h", "3p-weekly"); ok {
		return dim(label)
	}

	var keys []string
	for k := range data.Quota {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if pct, ok := firstValidPercent(data.Quota, keys); ok {
		return dim(fmt.Sprintf("Plan %d%%", pct))
	}
	return dim("Plan --%")
}

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	return utf8.RuneCountInString(stripANSI(s))
}

func renderLeft(data *StatusLineData) string {
	var parts []string
	if data.Vim != nil {
		switch data.Vim.Mode {
		case "INSERT":
			parts = append(parts, "\x1b[32m-- INSERT --\x1b[0m")
		case "VISUAL":
			parts = append(parts, "\x1b[35m-- VISUAL --\x1b[0m")
		case "VISUAL LINE":
			parts = append(parts, "\x1b[35m-- V-LINE --\x1b[0m")
		}
	}
	parts = append(parts, dim("? for shortcuts"))
	return strings.Join(parts, "  ")
}

func renderRight(data *StatusLineData) string {
	var items []string

	// 1. 실행 모드 표시기
	if m := strings.TrimSpace(data.CycleMode); m != "" && m != "default" && m != "normal" {
		items = append(items, renderModeLabel(m))
	}

	// 2. 모델 이름 + Effort 표시기
	if modelBadge := renderModelWithBadge(data); modelBadge != "" {
		items = append(items, modelBadge)
	}

	// 3. 실행 중인 서브에이전트 수
	runningSubagents := 0
	for _, sa := range data.Subagents {
		st := strings.ToLower(strings.TrimSpace(sa.Status))
		if st == "running" || st == "working" || st == "initializing" {
			runningSubagents++
		}
	}
	if runningSubagents > 0 {
		items = append(items, dim(fmt.Sprintf("%d subagent(s)", runningSubagents)))
	}

	// 4. 백그라운드 태스크 수
	if data.TaskCount > 0 {
		items = append(items, dim(fmt.Sprintf("%d task(s) · /tasks", data.TaskCount)))
	}

	// 5. 최우측: 컨텍스트 사용량(Ctx) 및 현재 모델 플랜 사용량(Plan)
	ctxPct := computeContextPercent(data)
	items = append(items, dim(fmt.Sprintf("Ctx %d%%", ctxPct)))
	items = append(items, renderPlanUsage(data))

	sep := dim(" · ")
	return strings.Join(items, sep)
}

func main() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		return
	}

	var data StatusLineData
	if err := json.Unmarshal(raw, &data); err != nil {
		return
	}

	left := renderLeft(&data)
	right := renderRight(&data)

	width := data.TerminalWidth - 2
	leftW := visibleWidth(left)
	rightW := visibleWidth(right)

	if width > leftW+rightW+2 {
		spaces := width - leftW - rightW
		fmt.Print(left + strings.Repeat(" ", spaces) + right)
	} else {
		fmt.Print(left + "  " + right)
	}
}

# agy 셋업 가이드 (Windows · macOS)

초기 Google Antigravity CLI(`agy`) 환경에 이 저장소의 커스텀 상태표시줄(`statusLine`)을 설치하는 가이드다. 운영체제별 사전 빌드 바이너리가 함께 포함되어 있어 Go 설치 없이 바로 적용할 수 있다.

- **구성:** 단일 행 커스텀 상태표시줄 바이너리(`agy-statusline`)와 `settings.json`의 `statusLine` 커맨드 훅 설정.
- `model`·`trustedWorkspaces`·인증 등 기존 사용자 설정은 유지한다. §0과 §3의 모델명·수치는 표시 형식을 설명하기 위한 가상 예시다.

## 운영 원칙

이 저장소는 불특정 다수가 참조하는 가이드다. 아래 원칙은 문서와 코드에 공통으로 적용된다.

- **공개 가능성:** 문서와 코드에 개인정보·민감정보를 넣지 않는다. 설명은 간결하게, 결과만 다루며, 특정 환경에 국한되지 않게 쓴다.
- **지침서 역할:** 이 문서는 따라 하기 위한 지침서다. 작업 이력이나 회고를 남기지 않는다.
- **변경 방식:** 설정이나 구현이 바뀌면 결과만 반영한다. 그 과정은 기록하지 않는다.
- **결과 예시:** 모든 변경 사항에는 적용 후의 결과를 보여 주는 예시를 함께 제시한다.
- **OS별 공통·차이:** 모든 설정과 커스텀 구현은 운영체제별로 공통인 부분과 다른 부분을 구분해 설명한다.
- **빌드 산출물:** 빌드가 필요한 구현은 지원하는 운영체제별 산출물을 함께 커밋해 재빌드 없이 적용할 수 있게 한다.
- **범위 밖 변경:** 이 가이드에 없는 내용을 추가하거나 바꾸려면 먼저 사용자에게 동의를 구한다.

## 설치 진행 순서

Windows와 macOS는 셸·기본 데이터 경로·바이너리 파일명·`settings.json`의 경로 표기에서 차이가 있다. `agy-statusline.go` 소스와 `StatusLineData` 처리 규칙(§3), `statusLine` JSON 구조(§2)는 두 OS에서 같다. 저장소 루트에 Windows(`agy-statusline.exe`)와 macOS Universal(`agy-statusline`) 산출물이 포함되어 있으므로 별도 빌드 없이 적용할 수 있다.

| 구분 | Windows | macOS |
|---|---|---|
| 셸 / 기본 데이터 경로 | PowerShell / `$env:USERPROFILE\.gemini\antigravity-cli` | zsh 또는 bash / `$HOME/.gemini/antigravity-cli` |
| 사전 빌드 바이너리 | `agy-statusline.exe` (`windows/amd64`) | `agy-statusline` (Universal `darwin/arm64` + `darwin/amd64`) |
| 설치 바이너리 경로 | `$env:USERPROFILE\.gemini\antigravity-cli\bin\agy-statusline.exe` | `$HOME/.gemini/antigravity-cli/bin/agy-statusline` |
| `statusLine.command` 표기 | `C:/Users/<사용자명>/.gemini/antigravity-cli/bin/agy-statusline.exe` | `/Users/<사용자명>/.gemini/antigravity-cli/bin/agy-statusline` |
| 설치 스크립트 | `install-windows.ps1` | `install-macos.sh` |

1. §1-1에서 운영체제에 맞는 설치 스크립트를 실행하거나, 바이너리를 복사하고 §2의 `statusLine` 키만 `settings.json`에 병합한다.
2. `agy-statusline.go`를 수정한 경우에만 §1-2의 명령으로 바이너리를 다시 빌드한다.
3. §1-3에서 샘플 페이로드 출력과 실제 `agy` 세션 상태표시줄을 확인한다.

## 공통 설정 찾아보기

| 절 | 내용 |
|---|---|
| §0 | 목표 상태와 항목별 표시 방식 |
| §1 | 커스텀 상태표시줄 설치·빌드 및 확인 |
| §2 | `settings.json`에 병합할 설정 |
| §3 | `StatusLineData` 스키마와 컨텍스트·플랜 계산 규칙 |
| §4 | 문제 해결 |

## 0. 목표 상태

기본 내장 상태표시줄 대신 커스텀 출력 한 줄만 렌더링한다(`stack_with_default: false`). 좌측에는 Vim 모드(활성 시)와 단축키 안내를, 우측에는 실행 모드·모델·서브에이전트·태스크 뒤에 **컨텍스트 사용률(`Ctx`)**과 **현재 모델의 플랜 사용률(`Plan`)**을 최우측에 표시한다. 다음은 상황별 출력 예시다.

```text
? for shortcuts                       auto · Gemini 4 Neon · Medium · 1 task(s) · /tasks · Ctx 14% · Plan 5h 15% Wk 7%
-- INSERT --  ? for shortcuts                   plan · Gemini 4 Argon · Medium · 1 subagent(s) · Ctx 32% · Plan Wk 25%
? for shortcuts                                   accept-edits · Claude Sonnet 4 · High · Ctx 45% · Plan 5h 50% Wk 20%
```

| 조각 | 위치 | 표시 조건·형식 |
|---|---|---|
| `-- INSERT --` / `-- VISUAL --` / `-- V-LINE --` | 좌측 | `vim.mode`가 `INSERT`(초록)·`VISUAL`(자주)·`VISUAL LINE`(자주)일 때만 표시(`NORMAL`은 숨김) |
| `? for shortcuts` | 좌측 | 항상 표시(`dim`) |
| `plan` / `auto` / `accept-edits` / `best-of-n` | 우측 | `cycle_mode`가 비어 있거나 `default`·`normal`이면 숨김. 모드별 색상(`plan` cyan, `auto` yellow, `accept-edits` green, `best-of-n` magenta, 기타 `dim`) |
| `<모델> · <Effort>` | 우측 | `model.display_name`(없으면 `model.id`)에서 괄호 effort 접미사를 분리해 표시. `agent.name`이 있으면 `<에이전트> (<모델 · Effort>)  /agents` |
| `<N> subagent(s)` | 우측 | 상태가 `running`·`working`·`initializing`인 서브에이전트가 1개 이상일 때만 표시 |
| `<N> task(s) · /tasks` | 우측 | `task_count > 0`일 때만 표시 |
| `Ctx <N>%` | 우측 끝 앞 | 현재 컨텍스트 사용률(반올림 정수, `0~100%`) |
| `Plan …` | 최우측 | 현재 모델에 매핑된 플랜 쿼터 **사용률**(남은 비율 아님). 5시간·주간 한도가 모두 있으면 `Plan 5h <N>% Wk <M>%`, 주간 전용이면 `Plan Wk <M>%`, 5시간 전용이면 `Plan 5h <N>%`, 유효 버킷이 없으면 `Plan --%` |

우측 항목 사이는 `dim` 색상의 ` · `로 구분한다. 좌측과 우측 사이는 `terminal_width - 2` 기준으로 공백 패딩해 양쪽 정렬하며, 터미널 폭이 좁으면 공백 2칸(`  `)으로 이어 붙인다. `agy` 실행 바이너리를 직접 패치하지 않고 공식 `statusLine` 커맨드 훅을 사용한다.

---

## 1. 커스텀 상태표시줄 설치 순서

설치 및 설정 변경은 `~/.gemini/antigravity-cli/` 범위로 한정한다. 다른 하네스나 도구의 설정 디렉터리는 건드리지 않는다.

> `agy` 내부에서 동작하는 AI 에이전트는 시스템 보호 경계 규칙으로 인해 `~/.gemini/antigravity-cli/settings.json`을 직접 읽거나 수정할 수 없다. 에이전트 세션에서 안내받은 경우에도 아래 설치 스크립트 실행 또는 수동 반영은 사용자가 일반 터미널에서 직접 수행한다.

### 1) 바이너리 배치와 `settings.json` 반영

#### 설치 스크립트 사용 (권장)

저장소 루트에서 운영체제에 맞는 스크립트를 실행한다. 두 스크립트 모두 ① `agy-statusline.go`와 OS별 사전 빌드 바이너리를 `~/.gemini/antigravity-cli/bin/`에 복사하고(바이너리가 없으면 `go build`로 자동 빌드), ② 기존 키를 유지한 채 §2의 `statusLine`만 `settings.json`에 병합하며, ③ 샘플 페이로드로 동작 결과를 바로 출력한다.

**Windows (PowerShell):**

```powershell
.\install-windows.ps1
```

**macOS (`zsh` / `bash`):**

```sh
./install-macos.sh
```

실행 결과 예시(macOS 기준, Windows는 경로만 `.exe`로 표시):

```text
Updated /Users/<사용자명>/.gemini/antigravity-cli/settings.json successfully.
Installed binary: /Users/<사용자명>/.gemini/antigravity-cli/bin/agy-statusline

Verification output:
? for shortcuts                       auto · Gemini 4 Neon · Medium · 1 task(s) · /tasks · Ctx 14% · Plan 5h 15% Wk 7%

Done! Run '/statusline on' in agy or restart agy to apply.
```

#### 수동 설치 (스크립트 없이 적용)

**Windows (PowerShell):**

```powershell
$binDir = "$HOME\.gemini\antigravity-cli\bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null
Copy-Item -Force .\agy-statusline.go, .\agy-statusline.exe $binDir
```

**macOS (`zsh` / `bash`):**

```sh
BIN_DIR="$HOME/.gemini/antigravity-cli/bin"
mkdir -p "$BIN_DIR"
cp ./agy-statusline.go ./agy-statusline "$BIN_DIR/"
chmod +x "$BIN_DIR/agy-statusline"
```

바이너리를 배치한 뒤 §2의 `statusLine` 키를 `~/.gemini/antigravity-cli/settings.json`에 병합한다.

### 2) 소스에서 직접 빌드 (선택)

사전 빌드 산출물이 저장소에 포함되어 있으므로 일반 설치에서는 이 단계를 건너뛴다. `agy-statusline.go`를 수정한 경우에만 Go 1.21 이상으로 다시 빌드한다. 바이너리에 로컬 파일 경로가 남지 않도록 반드시 `-trimpath -ldflags="-s -w"`를 함께 사용한다.

**Windows (PowerShell) — `windows/amd64`:**

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o .\agy-statusline.exe .\agy-statusline.go
```

**macOS (`zsh` / `bash`) — 현재 아키텍처 단일 빌드:**

```sh
CGO_ENABLED=0 GOCACHE=/tmp/go-cache go build -trimpath -ldflags="-s -w" -o ./agy-statusline ./agy-statusline.go
chmod +x ./agy-statusline
```

**macOS (`zsh` / `bash`) — 저장소 배포용 산출물 일괄 빌드 (macOS Universal + Windows x64):**

```sh
CGO_ENABLED=0 GOCACHE=/tmp/go-cache GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o /tmp/agy-statusline-arm64 ./agy-statusline.go
CGO_ENABLED=0 GOCACHE=/tmp/go-cache GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /tmp/agy-statusline-amd64 ./agy-statusline.go
lipo -create -output ./agy-statusline /tmp/agy-statusline-arm64 /tmp/agy-statusline-amd64
chmod +x ./agy-statusline
rm -f /tmp/agy-statusline-arm64 /tmp/agy-statusline-amd64

CGO_ENABLED=0 GOCACHE=/tmp/go-cache GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ./agy-statusline.exe ./agy-statusline.go
```

빌드 산출물 확인 예시(macOS):

```sh
file ./agy-statusline ./agy-statusline.exe
```

```text
./agy-statusline:     Mach-O universal binary with 2 architectures: [x86_64:Mach-O 64-bit executable x86_64] [arm64]
./agy-statusline.exe: PE32+ executable (console) x86-64, for MS Windows
```

### 3) 설치 후 확인

샘플 `StatusLineData` JSON을 설치된 바이너리에 파이프로 전달해 출력을 확인한다.

**Windows (PowerShell):**

```powershell
$sample = '{"model":{"id":"gemini-4-neon-medium","display_name":"Gemini 4 Neon (Medium)","effort":"medium"},"context_window":{"used_percentage":14.2,"context_window_size":1048576},"quota":{"gemini-5h":{"remaining_fraction":0.85},"gemini-weekly":{"remaining_fraction":0.93}},"cycle_mode":"auto","task_count":1,"terminal_width":120}'
$sample | & "$HOME\.gemini\antigravity-cli\bin\agy-statusline.exe"
```

**macOS (`zsh` / `bash`):**

```sh
printf '%s' '{"model":{"id":"gemini-4-neon-medium","display_name":"Gemini 4 Neon (Medium)","effort":"medium"},"context_window":{"used_percentage":14.2,"context_window_size":1048576},"quota":{"gemini-5h":{"remaining_fraction":0.85},"gemini-weekly":{"remaining_fraction":0.93}},"cycle_mode":"auto","task_count":1,"terminal_width":120}' \
  | "$HOME/.gemini/antigravity-cli/bin/agy-statusline" && echo ""
```

기대 출력(Windows · macOS 공통):

```text
? for shortcuts                       auto · Gemini 4 Neon · Medium · 1 task(s) · /tasks · Ctx 14% · Plan 5h 15% Wk 7%
```

실제 `agy` 세션에서는 `agy`를 재시작하거나 TUI에서 `/statusline on`을 입력한다. 하단 단일 행 우측 끝에 `Ctx <N>% · Plan …`가 표시되면 적용이 완료된 것이다.

---

## 2. `~/.gemini/antigravity-cli/settings.json` — 이 가이드가 관리하는 키만

아래 `"statusLine"` 키만 넣는다(파일이 없으면 생성, 있으면 해당 키만 병합). `model`, `trustedWorkspaces` 등 기존 사용자·머신별 설정은 그대로 둔다.

**Windows (`$env:USERPROFILE\.gemini\antigravity-cli\settings.json`):**

```json
{
  "statusLine": {
    "type": "command",
    "command": "C:/Users/<사용자명>/.gemini/antigravity-cli/bin/agy-statusline.exe",
    "enabled": true,
    "stack_with_default": false
  }
}
```

**macOS (`$HOME/.gemini/antigravity-cli/settings.json`):**

```json
{
  "statusLine": {
    "type": "command",
    "command": "/Users/<사용자명>/.gemini/antigravity-cli/bin/agy-statusline",
    "enabled": true,
    "stack_with_default": false
  }
}
```

| 키 | 값 | 설명 |
|---|---|---|
| `type` | `"command"` | 외부 프로세스 훅으로 상태표시줄 출력 생성 |
| `command` | 바이너리 절대 경로 | OS별 설치 경로 지정. Windows에서도 JSON 이스케이프 오류를 피하기 위해 슬래시(`/`)를 사용 |
| `enabled` | `true` | 커스텀 상태표시줄 활성화 |
| `stack_with_default` | `false` | 내장 기본 상태표시줄을 숨기고 커스텀 출력만 단일 행으로 표시(`true`면 두 줄 중복) |

- `agy` 실행 바이너리(예: Windows `%LOCALAPPDATA%\agy\bin\agy.exe`)는 코드 서명이 적용되어 있으며 자동 업데이트 시 덮어써진다. 바이너리를 직접 수정하지 않고 반드시 위 `statusLine` 커맨드 훅을 사용한다.

---

## 3. `StatusLineData` 스키마와 컨텍스트·플랜 계산 규칙

`agy`는 `settings.json`의 `statusLine`이 활성화되어 있으면 상태표시줄을 갱신할 때마다 `command` 프로세스를 실행하고 `stdin`으로 아래 구조의 JSON을 전달한다. 프로세스가 `stdout`으로 출력한 문자열(개행 제외)이 상태표시줄에 렌더링된다.

```json
{
  "agent": {
    "name": "string"
  },
  "context_window": {
    "total_input_tokens": 0,
    "total_output_tokens": 0,
    "context_window_size": 1048576,
    "current_usage": {
      "input_tokens": 0,
      "output_tokens": 0,
      "cache_creation_input_tokens": 0,
      "cache_read_input_tokens": 0
    },
    "used_percentage": 14.2,
    "remaining_percentage": 85.8
  },
  "cycle_mode": "auto",
  "model": {
    "id": "gemini-4-argon-medium",
    "display_name": "Gemini 4 Argon (Medium)",
    "effort": "medium"
  },
  "quota": {
    "gemini-argon-wtu-weekly": {
      "remaining_fraction": 0.75,
      "remaining_amount": null,
      "reset_time": "2026-11-05T00:00:00Z",
      "reset_in_seconds": 555210,
      "disabled": false
    },
    "gemini-5h": { "remaining_fraction": 0.85 },
    "gemini-weekly": { "remaining_fraction": 0.93 },
    "3p-5h": { "remaining_fraction": 0.50 },
    "3p-weekly": { "remaining_fraction": 0.80 }
  },
  "subagents": [
    { "name": "researcher", "role": "search", "status": "running" }
  ],
  "task_count": 0,
  "terminal_width": 120,
  "vim": {
    "mode": "NORMAL"
  }
}
```

### 컨텍스트 사용률 (`Ctx`)

구현(`agy-statusline.go`)은 아래 우선순위로 컨텍스트 사용률을 계산하고 `0~100` 정수로 반올림·클램프한다.

1. `context_window.used_percentage`
2. `100 - context_window.remaining_percentage`
3. `current_usage` 토큰 합계(없으면 `total_input_tokens + total_output_tokens`) ÷ `context_window_size × 100`
4. 모두 없으면 `0%`

### 플랜 쿼터 매핑 (`Plan`)

각 버킷의 사용률(%)은 `round((1.0 - remaining_fraction) * 100)`으로 계산한다. `disabled: true`이거나 `remaining_fraction`이 `null`인 버킷은 제외한다.

| 우선순위 | 조건 (`model.id` / `model.display_name`) | 매핑할 `quota` 버킷 키 | 표시 예시 |
|---|---|---|---|
| 1 | 전용 버킷 활성 모델 (`argon`·`carbon`·`neon`·`hydrogen`) | 해당 코드네임 포함 활성 버킷 (`*5h*`, `*weekly*`/`*7d*`, 기타) | `Plan Wk 25%` 또는 `Plan 5h 15% Wk 7%` |
| 2 | 서드파티(`3p`) 모델 (`claude`·`gpt`·`sonnet`·`opus`·`haiku`·`codex`·`o1-`·`o3-`·`o4-`) | `3p-5h`, `3p-weekly` | `Plan 5h 50% Wk 20%` |
| 3 | Gemini 통합 풀 (`gemini` 포함) | `gemini-5h`, `gemini-weekly` | `Plan 5h 15% Wk 7%` |
| 4 | 폴백 | `gemini-5h`/`gemini-weekly` → `3p-5h`/`3p-weekly` → 사전순 첫 활성 버킷 → 없음 | `Plan <N>%` 또는 `Plan --%` |

---

## 4. 문제 해결

| 증상 | 원인 | 조치 |
|---|---|---|
| 커스텀 상태표시줄이 보이지 않음 | `statusLine.enabled`가 `false`이거나 실행 중인 세션에 미반영 | §2 설정을 확인한 뒤 `agy`를 재시작하거나 TUI에서 `/statusline on` 실행 |
| 기본 상태표시줄과 커스텀 줄이 두 줄로 중복됨 | `stack_with_default`가 `true` | `settings.json`에서 `"stack_with_default": false`로 변경 |
| `Plan --%`만 표시됨 | `quota`가 비어 있거나 모든 버킷이 `disabled: true` / `remaining_fraction: null` | 정상 폴백 동작. 세션에서 첫 쿼터 정보가 수신된 뒤 갱신 여부 확인 |
| Windows에서 경로 오류 또는 실행 실패 | `settings.json`의 백슬래시(`\`) 이스케이프 누락 또는 잘못된 사용자명 | `command`를 슬래시(`/`) 절대 경로로 수정하거나 `.\install-windows.ps1` 재실행 |
| macOS에서 `Permission denied` 또는 실행 차단 경고 | 실행 비트 누락 또는 브라우저 다운로드 시 `com.apple.quarantine` 속성 부여 | `chmod +x "$HOME/.gemini/antigravity-cli/bin/agy-statusline"` 실행. 격리 경고 시 `xattr -d com.apple.quarantine "$HOME/.gemini/antigravity-cli/bin/agy-statusline"` 또는 §1-2로 재빌드 |
| `agy` 에이전트가 `settings.json` 수정에 실패함 | 시스템 보호 경계 규칙으로 `~/.gemini/antigravity-cli/settings.json` 직접 쓰기 차단 | 사용자가 일반 터미널에서 OS별 설치 스크립트(§1-1)를 직접 실행 |

추가 주의사항:

- 터미널 폭이 좌·우 항목 길이 합보다 좁으면 양쪽 정렬 패딩 대신 공백 2칸(`  `)으로 이어 붙여 출력한다.
- `agy-statusline.go`를 수정한 뒤에는 OS별 빌드 산출물(`agy-statusline.exe`, `agy-statusline`)도 §1-2 절차로 함께 갱신한다.

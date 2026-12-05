# pzbackup

Project Zomboid 세이브 자동 백업 CLI. [go-cli-app-template](https://github.com/hillfolk/go-cli-app-template) 기반 (Cobra + Bubble Tea 진행 TUI + 평문 폴백).

- `~/Zomboid/Saves/<모드>/<월드>` 의 **모든 월드**를 스캔해 **변경된 월드만** zip 으로 백업
- 게임이 저장 중인 월드는 건너뛰고(`--quiet`), 압축 도중 세이브가 바뀌면 그 zip 을 버리고 다음 주기에 재시도
- 복원 전 현재 세이브를 `pre-restore` 태그로 자동 백업 → 복원도 되돌릴 수 있음

## 설치

### 배포판 다운로드 (Go 불필요)

[Releases](https://github.com/hillfolk/pzbackup/releases/latest) 에서 OS에 맞는 파일을 받아 압축을 풉니다.

| OS | 파일 |
| --- | --- |
| macOS (Apple Silicon) | `pzbackup_<버전>_darwin_arm64.tar.gz` |
| macOS (Intel) | `pzbackup_<버전>_darwin_amd64.tar.gz` |
| Windows | `pzbackup_<버전>_windows_amd64.zip` |
| Linux | `.tar.gz` 또는 `.deb` / `.rpm` / `.apk` |

```bash
# macOS / Linux 예시
tar xzf pzbackup_*_darwin_arm64.tar.gz
sudo mv pzbackup /usr/local/bin/
# macOS: 서명되지 않은 바이너리라 Gatekeeper가 막으면
xattr -d com.apple.quarantine /usr/local/bin/pzbackup
```

Windows 는 zip 안의 `pzbackup.exe` 를 PowerShell / 명령 프롬프트에서 실행합니다 (`pzbackup.exe watch`). 세이브 기본 경로는 `%USERPROFILE%\Zomboid\Saves` 입니다.

### Go 로 설치

```bash
go install github.com/hillfolk/pzbackup@latest
```

### 소스에서 빌드

```bash
make build            # bin/pzbackup
make install          # $GOBIN 에 설치
```

## 사용법

```bash
# 게임 켤 때 같이 띄워두기 — 5분마다 변경된 월드 백업 (ctrl-c 로 종료)
pzbackup watch
pzbackup watch --interval 2m --keep 20

# 지금 한 번 백업 (터미널이면 진행 TUI 표시)
pzbackup backup
pzbackup backup --force          # 변경 없어도 전부

# 백업 목록
pzbackup list
pzbackup list Sandbox/2026-11-14_15-25-28

# 복원 (게임 종료 후!) — 백업 ID 또는 "모드/월드"(= 최신 백업)
pzbackup restore Sandbox/2026-11-14_15-25-28/20261205-092914
pzbackup restore Sandbox/2026-11-14_15-25-28 -y
```

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `--saves` | `~/Zomboid/Saves` | 세이브 디렉터리 |
| `--dest` | `~/Backup/Zomboid` | 백업 저장 위치 |
| `--interval` (watch) | `5m` | 변경 확인 주기 |
| `--keep` (watch, backup) | `10` | 최근 N개 보관 + 백업이 있는 최근 7일은 하루 1개씩 추가 보관. `pre-restore` 는 삭제 안 함, `0` 이면 무제한 |
| `--quiet` (watch, backup) | `10s` | 이 시간 안에 수정된 월드는 저장 중으로 보고 건너뜀 (`0` 이면 끔) |
| `--force` (backup) | `false` | 변경 여부와 무관하게 백업 |
| `-y` (restore) | `false` | 확인 프롬프트 생략 |
| `--no-tui` | `false` | TUI 대신 평문 출력 |

## 백업 레이아웃

```
~/Backup/Zomboid/
├── .state.json                                  # 월드별 마지막 백업 fingerprint
└── Sandbox/2026-11-14_15-25-28/
    ├── 20261205-092914.zip
    └── 20261205-101500_pre-restore.zip          # restore 직전 안전 백업
```

변경 감지는 월드 폴더의 (파일 수, 총 크기, 최신 mtime) fingerprint 를 `.state.json` 과 비교합니다.

## 구조

```
cmd/                 backup · watch · list · restore · version 서브커맨드
app/handler/         BackupHandler / RestoreHandler (progress.Reporter 에만 의존)
internal/zomboid/    세이브 디렉터리 탐색 + fingerprint
internal/archive/    zip 생성(.tmp → rename 원자적 쓰기) / 해제(zip-slip 방지)
internal/backup/     백업 저장소(목록·해석·state) · 복원 스왑 · 보관 정책
internal/progress/   템플릿의 TUI / Plain / Recording Reporter
```

## 개발

```bash
make test    # go test -race ./...
make lint    # golangci-lint
```


## 라이선스

[MIT](LICENSE)

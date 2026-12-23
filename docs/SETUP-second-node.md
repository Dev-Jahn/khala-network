# 두 번째 노드 셋업 — §9.4 실기기 존재 증명용

> 2026-08-12 mini에서 실증 완료된 절차. 대상: 개인 tailnet의 아무 노드. 소요 ~5분.
>
> **현행 상태:** b200은 사용기한 만료로 회수됐다(마지막 활동 2026-09-24). 0·3·4절과 트러블슈팅은 b200이 업스트림
> 노드이던 당시의 실증 기록으로 남긴다. 설치(1·2·5절)는 0.7.0부터 GitHub Releases +
> `install.sh` 경로로 바뀌어 아래는 그 현행 절차다. 설치의 정본은 README의 Install 절.

## 0. ssh 전제 (한 번만)

⚠️ **b200 FQDN의 22번 포트는 컨테이너 sshd가 아니다** (호스트/tailscaled 계층의 다른
문). 컨테이너의 진짜 sshd는 **49001**이고 jahn의 authorized_keys는 그쪽에만 걸려
있다 — mini 실측(2026-08-12)에서 유저가 밟은 함정. `~/.ssh/config`에 별칭을 등록한다:

```
Host b200
    HostName b200-2.tail6c736b.ts.net
    User jahn
    Port 49001
```

(개인망→b200은 FQDN만 닿는다 — DESIGN §2/D8.) 키가 없으면:
`ssh-copy-id -p 49001 jahn@b200-2.tail6c736b.ts.net`. 확인: `ssh b200 echo ok`.

## 1. khala 설치 + 클러스터 설정 (새 노드에서)

전제: Claude Code 2.1.239 이상(설치기는 검사만 하고 설치하지 않는다), `curl` 또는
`wget`, 업스트림 노드로 가는 batch SSH(지금 안 닿으면 경고만 하고 계속한다 — sync가
재시도).

```sh
curl -fsSL https://raw.githubusercontent.com/Dev-Jahn/khala-network/main/install.sh | \
    sh -s -- --name mini --mailbox <upstream> <user@upstream-host>
```

또는 이미 합류한 노드에서 원격으로 (같은 `install.sh`를 ssh로 흘려 보낸다):

```sh
khala invite <ssh-target> --name mini
```

`invite`는 업스트림 좌표를 config의 `peer <upstream>` 값에서 읽는다. 그 값이 로컬 ssh
별칭이면(또는 bootstrap config라 peer 줄이 없으면) `--mailbox-coord <user@host>`로
이식 가능한 좌표를 준다.

`install.sh`가 하는 일: Claude 플러그인 마켓플레이스 추가 + `khala` 플러그인 설치/갱신
→ 플러그인에 번들된 CLI를 `~/.local/bin/khala`에 설치 (PATH에 없으면 경고; `--fix-path`를
주면 셸 시작 파일에 PATH export를 넣는다) → `khala init mini` + 클러스터 config 기록 →
릴리스 에셋 `khala-link-<os>-<arch>`(`releases/download/v<version>/`)를
`~/.khala/bin/khala-link`로 수령 → `khala node ensure` → `~/.claude/settings.json`의
`crossSessionInbound`를 `accept`로 → `khala status` 첫 줄 확인.

## 2. 결과 config

`install.sh`가 쓰는 join config는 정확히 이렇다 (`khala init`이 만든 기본 `mailbox mini`
줄은 남지 않는다):

```
self mini
peer <upstream> <user@upstream-host>
mailbox <upstream>
ttl 120
```

`~/.khala/config`가 이미 있고 이것과 다르면 `install.sh`는 덮어쓰지 않고 차이를 보여 준
뒤 멈춘다.

## 3. 존재 증명 왕복 (§9.4 문면 그대로)

b200 쪽 세션 A는 이미 보냈다 — **pen@b200이 mini의 세션 앞으로 보낸 메시지가 b200
업스트림 노드 spool에 대기 중이다** (아래 4). mini 쪽:

```sh
# B(수신 세션)로서 수거 + 드레인
KHALA_SESSION=proof ~/.local/bin/khala sync
KHALA_SESSION=proof ~/.local/bin/khala inbox --drain
```

메시지가 보이면 §9.4 전반부 성립. 이어서 회신(역방향 + ack 왕복 확인):

```sh
KHALA_SESSION=proof ~/.local/bin/khala send pen@b200 -m "existence proven from mini"
KHALA_SESSION=proof ~/.local/bin/khala sync
```

b200 쪽 확인(pen이 자기 sync에서 ack까지 정산하는 것)은 pen 세션이 다음 폴링에서
자동으로 한다 — 사람이 할 일은 여기까지다.

## 4. b200 쪽 선행 작업 (pen이 미리 해둠 — 참고용)

- pen이 `send <session>@mini`로 메시지를 발신함에 안착시켜 둔다. b200이 업스트림 노드이므로
  pen의 sync가 그것을 `spool/for/mini/`에 올려 두고, mini의 첫 pull이 가져간다.
- b200 프로덕션 config는 그대로 (`self b200` + `mailbox b200` — 업스트림 노드는 기다리는
  쪽, peer 항목 불요).

## 5. 중계 데몬 — `khala link`

업스트림 폴링(§3)만으로도 칼라는 완전 동작한다. 중계 데몬은 그 위에 **초 단위 전파**를
얹는 상시 연결이다. 따로 깔 것은 없다: 1의 `install.sh`가 `khala-link`를 릴리스에서 받고
`khala node ensure`로 relay(`khala link`)와 notifier(`khala-link conduit`)를 호스트의
서비스 관리자(`systemd --user` → macOS LaunchAgent → 잠금 `setsid` 폴백) 아래 띄운다.
플러그인 SessionStart 훅도 `node ensure`를 돌리고, `~/.khala/bin/khala-link`가 없으면
릴리스 수령을 백그라운드로 시작한다.

```sh
~/.local/bin/khala node ensure   # 멱등 — 다시 돌려도 무해
~/.local/bin/khala status        # 첫 줄 runtime: …
```

- 끊기면 알아서 지터 재접속한다(잠자기 후 포함). 세우고 잊어라.
- 교체하고 싶으면 `~/.local/bin/khala link restart`.
- 중계 데몬이 없거나 죽어도 §3의 sync/watch가 그대로 나른다 — 지연만 분 단위로 하강.

## 트러블슈팅

- `Permission denied (publickey)` → 0번의 포트 확인부터: 22로 붙고 있으면 그 문은
  컨테이너가 아니다. ssh config의 `Port 49001` + ssh-copy-id도 `-p 49001`.
- rsync 타임아웃 → tailscale 상태 확인 (`tailscale status | grep b200`), FQDN으로
  ping. 그래도 안 되면 그 출력 그대로 pen에게(= b200 리포 review/에 파일로).
- `mailbox 후보가 없습니다` → 2의 주의 항목 (`mailbox mini` 줄 미삭제).
- sync가 수 초 걸림 → DERP 경유 ssh 왕복(pull-settle-push-pull) 비용으로 정상
  (mini 실측).
- 메시지 본문에 코드/백틱을 넣을 때 → `-m` 대신 **stdin(heredoc)** 으로: 셸이 백틱을
  명령 치환으로 실행한다 (b200 실사고, 2026-08-12).

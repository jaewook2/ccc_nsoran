# CCC xApp 인수 메모

ns-3 mmWave 시뮬레이터가 구현한 E2SM-CCC에 맞춘 Near-RT RIC xApp이다. RIC 플랫폼을 CCC용으로 고치지 않는다. xApp이 대상 mmWave gNB의 E2 노드로 기존 E2AP RIC Control Request를 보내고, 헤더와 메시지 octet string만 UTF-8 JSON이다.

O-RAN SC `ric-app/ccc`는 저장소만 있고 구현이 없다. `ric-app-rc`는 E2SM-RC 핸드오버라 이 경로가 아니다. srsRAN `simple_ccc_xapp.py`는 `O-RRMPolicyRatio`라서 ns-3 ASM/on-off에 맞지 않는다.

## 하지 말 것

- RIC E2 termination, E2AP 절차, RAN function 라우팅을 CCC 전용으로 수정하지 않는다.
- FlexRIC, ns-O-RAN-gym, KPM(`kpimon-go`), RC xApp을 바꾸지 않는다.
- `O-NESPolicy.antennaMask`와 포트 파워를 보내지 않는다.
- CCC를 LTE eNB E2 노드로 보내지 않는다. LTE eNB는 KPM과 RC만 등록한다.
- CCC Indication이나 의미 있는 Control Outcome을 기대하지 않는다. gNB는 둘 다 만들지 않는다.
- ASN.1 E2SM-CCC로 인코딩하지 않는다. 헤더와 메시지 octet string은 UTF-8 JSON이다.
- RAN function ID 4를 가정하고 보내지 않는다. E2 Setup에 광고된 ID와 style을 읽는다.
- descriptor의 `rxMessages`에 `RIC_CONTROL_ACK`를 넣지 않는다. RC와 ACK 라우트를 나누게 된다. ACK는 e2term이 보낸 쪽으로 되돌릴 때만 이 xApp 로그에 남는다.

## 코드

루트는 `/home/ionlab/ccc_nsoran/ccc`.

| 경로 | 역할 |
|---|---|
| `cmd/ccc.go` | 프로세스 시작 |
| `control/grpcserver.go` | 외부 gRPC `ccc.MsgComm/SendCccControl`, 기본 포트 7778 |
| `control/control.go` | JSON을 E2AP RIC Control로 싸고 RMR 12040 송신. ACK/Failure는 로그만 |
| `control/nodes.go` | RNIB gNB 이름 목록 후 e2mgr `GET /v1/nodeb/<name>` |
| `control/e2ap.go` | RC와 같은 E2AP C 래퍼. 헤더/메시지는 바이트 그대로 octet string |
| `payload/message.go` | 외부 필드를 ns-3 JSON으로 변환 |
| `payload/node.go` | OID, style, gNB ID와 cell id 매칭 |
| `protocol/grpc/ricmsgcommrpc/proto/ccc.proto` | 외부 명령 스키마 |
| `e2ap/` | `rc_nsoran/rc/e2ap` 복사본. `docker build .` 컨텍스트 안에 두기 위한 것. RC 원본을 수정하지 않는다 |
| `config/config-file.json` | `dms_cli onboard`에 쓰는 descriptor. 런타임 `CFG_FILE`도 이 파일 |
| `config/schema.json` | controls 검증용. 비어 있음 |
| `routes.txt` | 기동 직후 시드. `12040`을 e2term `service-ricplt-e2term-rmr-alpha.ricplt:38000`으로 |
| `Dockerfile` | 이 디렉터리에서 `docker build .` |

`go test ./payload`는 JSON과 노드 선택을 검사한다. `control`은 cgo와 `libe2apwrapper`가 있어야 빌드된다.

## 외부 명령은 고정 필드다

호출자가 ns-3 JSON을 그대로 보내지 않는다. gRPC `CccControlReq`만 받는다.

| 필드 | 필수 | 값 |
|---|---|---|
| `cellId` | 예 | 십진 문자열. `"2"`. 앞자리 0 없음 |
| `asmMode` | ASM일 때 | 정수 1..6. 0이면 비움. style 2 |
| `administrativeState` | on/off일 때 | `on`,`off`,`Unlocked`,`Locked`,`shuttingdown`,`1`,`0`,`true`,`false`. 대소문자 무시. style 3 |
| `ranName` | 아니오 | 있으면 그 E2 inventory name만 후보 |
| `ricRequestorId` | 아니오 | 0이면 설정의 1004 |

한 요청에 `asmMode`와 `administrativeState` 중 하나만 넣는다. 다른 키는 proto에 없다.

xApp이 만드는 헤더:

- ASM: `{"format1":{"ric_style_type":2}}`
- on/off: `{"format1":{"ric_style_type":3}}`

메시지는 format 2, 셀 하나, PLMN `"111"`, `nRCellIdentity`는 `cellId`. 구조 이름은 `AsmMode` 또는 `CellOnOff`이다. `asmMode` 4는 ASM3이다. 모드 1 Active, 2 ASM1, 3 ASM2, 4 ASM3, 5 ASM4, 6 OFF.

## 노드 선택

1. RNIB `GetListGnbIds()`에서 `InventoryName`만 읽는다. `NbIdentity`에 `ConnectionStatus` 필드가 없어서 그 필드를 보면 빌드가 실패한다. 연결 여부는 e2mgr JSON의 `connectionStatus`로 본다.
2. `controls.e2mgrUrl` + `/v1/nodeb/<name>`. 기본 URL은 `http://service-ricplt-e2mgr-http.ricplt.svc.cluster.local:3800`.
3. 조건은 모두 맞아야 한다. nodeType이 ENB가 아님. RAN function OID `1.3.6.1.4.1.53148.1.2.2.4`. definition JSON에 요청한 style이 있음. gNB ID 바이트가 cell id ASCII로 시작하고 나머지는 0. 예: cell `2`는 hex `32000000`. 정수 `00000002`는 불일치.
4. 후보가 하나가 아니면 보내지 않는다. function id는 Setup에 있는 값을 쓴다. 지금 ns-3 구현은 4이지만 코드에 4를 고정하지 않는다.
5. RMR MEID에 넣는 라우팅 키는 그 노드의 `RanName`이다. xapp-frame v0.8.3은 `Meid.RanName`만 RMR MEID로 복사한다.

## 송신과 응답

RMR 타입 `12040`(`RIC_CONTROL_REQ`). E2AP에는 RICrequestID, RANfunctionID, JSON 헤더, JSON 메시지만 넣는다. `RICcontrolAckRequest`는 넣지 않는다.

gRPC `rspCode` 0은 RMR 전송 성공이다. 셀 적용 성공이 아니다. ACK outcome `0000`도 적용 결과가 아니다. 적용 확인은 ns-3 로그 `Cell <id> CCC style <2|3> asmMode <n>`와 이어지는 `ASM <old> -> <new>`다.

ns-3 쪽 전제: 대상 gNB에 `CccSupportAsmMode` 또는 `CccSupportOnOff`. ASM 2..5이면 `AsmStateMachine`도 true. 모드 6은 그 gNB의 `SetAsmMode`가 LTE RRC로 이어진다. xApp은 LTE eNB에 따로 명령을 보내지 않는다.

## 배포

kpimon-go와 같은 절차다. 차트 버전과 이미지 태그는 둘 다 `1.0.0`. 이미지 참조는 `example.com:80/ccc:1.0.0`. 태그를 바꾸면 `config/config-file.json`의 `image.tag`와 `docker build -t`를 같이 바꾼 뒤 containerd에 그 이름으로 import한다.

```bash
cd /home/ionlab/ccc_nsoran/ccc
docker build --no-cache -t example.com:80/ccc:1.0.0 .
docker save example.com:80/ccc:1.0.0 -o ccc_1_0_0.tar
ctr -n k8s.io images import ccc_1_0_0.tar

export CHART_REPO_URL=http://0.0.0.0:8090
dms_cli onboard ./config/config-file.json ./config/schema.json
dms_cli install ccc 1.0.0 ricxapp
```

`CHART_REPO_URL`이 없으면 onboarder 기본값은 `http://0.0.0.0:8080`이다. ChartMuseum은 8090이다.

| 항목 | 값 |
|---|---|
| Deployment | `ricxapp-ccc` |
| Namespace | `ricxapp` |
| 재시작 | `kubectl rollout restart deployment ricxapp-ccc -n ricxapp` |
| gRPC Service | `service-ricxapp-ccc-grpc-server.ricxapp:7778` |
| RMR Service | `service-ricxapp-ccc-rmr` |
| 프로세스 설정 | `CFG_FILE=/opt/ric/config/config-file.json`. Helm이 이 경로에 descriptor를 마운트한다 |

호스트에는 `grpcurl`이 없고, Service DNS는 클러스터 안에서만 풀린다.

```bash
curl -sSL -o /tmp/grpcurl.tgz https://github.com/fullstorydev/grpcurl/releases/download/v1.9.1/grpcurl_1.9.1_linux_x86_64.tar.gz
tar -C /usr/local/bin -xzf /tmp/grpcurl.tgz grpcurl
kubectl port-forward -n ricxapp svc/service-ricxapp-ccc-grpc-server 7778:7778
grpcurl -plaintext -d '{"cellId":"2","asmMode":4}' localhost:7778 ccc.MsgComm/SendCccControl
```

셀 2를 끄는 명령은 `{"cellId":"2","administrativeState":"off"}`다.

## 이미 겪은 빌드 오류

`control/nodes.go`에서 `gnb.ConnectionStatus`를 참조하면 `*entities.NbIdentity`에 그 필드가 없어 `go build`가 실패한다. 이름만 읽고, 연결 상태는 e2mgr 응답으로 판단한다.

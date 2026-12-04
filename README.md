# ccc_nsoran

Near-RT RIC에서 ns-3 mmWave 셀을 제어하기 위한 두 xApp이다. RIC 플랫폼(e2term, e2mgr, submgr)은 수정하지 않는다.

- 저장소: https://github.com/jaewook2/ccc_nsoran
- 브랜치: `ccc`

| 디렉터리 | 역할 |
|---|---|
| `ccc` | 외부 명령을 E2SM-CCC RIC Control로 보낸다. 기지국과 직접 통신하는 쪽이다. |
| `policy` | KPIMON이 InfluxDB에 넣은 측정값을 읽고, 정책을 만들면 `ccc`의 gRPC로 넘긴다. E2에는 붙지 않는다. |

둘은 따로 빌드하고 따로 배포한다. 실행 중에는 `policy`가 `ccc` 서비스 주소만 호출한다.

## ccc

ns-3 mmWave gNB가 받는 E2SM-CCC에 맞춘 xApp이다. 호출자가 JSON을 직접 만들지 않는다. gRPC 필드만 받고, xApp이 UTF-8 JSON 헤더와 메시지를 E2AP RIC Control Request의 octet string으로 넣어 보낸다.

- 서비스: `ccc.MsgComm/SendCccControl`
- 포트: 7778
- RMR: `RIC_CONTROL_REQ`(12040)만 송신. `RIC_CONTROL_ACK`는 수신 라우트에 넣지 않는다.
- 대상: CCC OID `1.3.6.1.4.1.53148.1.2.2.4`를 광고한 mmWave gNB 하나. LTE eNB에는 보내지 않는다.
- RAN function ID는 E2 Setup에 있는 값을 쓴다. 코드에 4를 고정하지 않는다.

외부 필드는 고정이다. 한 요청에 `asmMode`와 `administrativeState` 중 하나만 넣는다.

| 필드 | 의미 |
|---|---|
| `cellId` | 십진 셀 ID. 예: `"2"` |
| `asmMode` | 1..6이면 style 2. 1 Active, 2 ASM1, 3 ASM2, 4 ASM3, 5 ASM4, 6 OFF |
| `administrativeState` | style 3. `on`/`off`, `Unlocked`/`Locked` 등 |
| `ranName` | 비우면 셀 ID로 노드를 찾는다 |
| `ricRequestorId` | 0이면 설정의 1004 |

`rspCode` 0은 RMR 전송 성공이다. 셀에 적용됐다는 뜻이 아니다. ACK outcome도 적용 결과가 아니다. 적용 확인은 ns-3 로그 `Cell <id> CCC style <2|3> asmMode <n>`와 그 다음 `ASM <이전> -> <이후>`다.

ns-3는 대상 gNB에서 `CccSupportAsmMode` 또는 `CccSupportOnOff`가 켜진 채로 E2 Setup을 해야 한다. ASM 2..5는 `AsmStateMachine`도 필요하다. 셀 2의 gNB ID는 ASCII `'2'`라서 e2mgr 이름 끝이 `32000000`이다.

### 설치

이미지 태그는 `config/config-file.json`의 `1.0.0`과 맞춘다. ChartMuseum은 8090이다.

```bash
cd /home/ionlab/ccc_nsoran/ccc
docker build --no-cache -t example.com:80/ccc:1.0.0 .
docker save example.com:80/ccc:1.0.0 -o ccc_1_0_0.tar
ctr -n k8s.io images import ccc_1_0_0.tar

export CHART_REPO_URL=http://0.0.0.0:8090
dms_cli onboard ./config/config-file.json ./config/schema.json
dms_cli install ccc 1.0.0 ricxapp
```

| 항목 | 값 |
|---|---|
| Deployment | `ricxapp-ccc` |
| Namespace | `ricxapp` |
| gRPC | `service-ricxapp-ccc-grpc-server.ricxapp:7778` |
| 재시작 | `kubectl rollout restart deployment ricxapp-ccc -n ricxapp` |
| 제거 | `dms_cli uninstall ccc ricxapp` |

이미지를 다시 만든 뒤에는 같은 태그로 `ctr import`하고 deployment를 재시작해야 한다. pull policy가 `IfNotPresent`다.

### 실행

호스트는 클러스터 DNS를 풀지 못한다. 포트포워드를 유지한 터미널에서 호출한다.

```bash
kubectl port-forward -n ricxapp svc/service-ricxapp-ccc-grpc-server 7778:7778
grpcurl -plaintext -d '{"cellId":"2","asmMode":1}' localhost:7778 ccc.MsgComm/SendCccControl
```

셀 2를 끄는 명령은 `{"cellId":"2","administrativeState":"off"}`다.

ACK 여부는 gRPC 응답이 아니라 ccc 로그에서 본다.

```bash
kubectl logs -n ricxapp deploy/ricxapp-ccc | grep "instance"
```

`CCC ACK requestor 1004 instance N`이면 E2 ACK가 온 것이다. `timed out waiting for ACK`이면 그 요청의 ACK는 오지 않았다.

## policy

KPIMON-go가 InfluxDB 2에 쓴 측정값을 10초마다 읽고, 등록된 서비스가 정책을 만들면 sink로 보낸다. 기본 서비스 `observe`는 샘플 수만 로그에 남기고 정책을 만들지 않는다. 그래서 기본 설정으로는 CCC에 명령이 나가지 않는다.

읽는 기본값:

| 설정 | 값 |
|---|---|
| URL | `http://ricplt-influxdb.ricplt:8086` |
| org / bucket / token | `my-org` / `kpimon` / `client` |
| measurement | `cellMetrics_gNB`, `UeMetrics_gNB` |
| 범위 | 최근 1분 |
| CCC 주소 | `service-ricxapp-ccc-grpc-server.ricxapp:7778` |

필드는 KPIMON이 넣은 키 그대로다. `cellID`가 있으면 그 값이 샘플의 셀이 된다.

서비스를 추가하려면 `policy/internal/service`에 `Service`를 구현하고 `Register`한다. `Decide`가 `Policy`를 반환하면 된다. CCC로 보낼 때는 `CellID`와 `Params`의 `asmMode` 또는 `administrativeState` 중 하나만 채운다. 설정에서 `service`를 그 이름으로 바꾸고 `sink`를 `ccc`로 바꾼다. `sink`가 `log`이면 정책을 출력만 한다.

### 설치

```bash
cd /home/ionlab/ccc_nsoran/policy
docker build --no-cache -t example.com:80/policy:1.0.0 .
docker save example.com:80/policy:1.0.0 -o policy_1_0_0.tar
ctr -n k8s.io images import policy_1_0_0.tar

export CHART_REPO_URL=http://0.0.0.0:8090
dms_cli onboard ./config/config-file.json ./config/schema.json
dms_cli install policy 1.0.0 ricxapp
```

| 항목 | 값 |
|---|---|
| Deployment | `ricxapp-policy` |
| Namespace | `ricxapp` |
| HTTP | 8080, `/ric/v1/health/alive`, `/ric/v1/health/ready` |
| 재시작 | `kubectl rollout restart deployment ricxapp-policy -n ricxapp` |

이 xApp은 RMR 포트가 없다. E2 구독과 RIC Control 인코딩은 `ccc`가 한다.

### 실행

클러스터 안에서는 위 Helm 설치로 기동한다. 로그에서 읽기 결과만 확인한다.

```bash
kubectl logs -n ricxapp deploy/ricxapp-policy
```

`service observe samples=N policies=0`이면 InfluxDB 읽기는 되었고 명령은 만들지 않은 상태다.

호스트에서 설정 파일만 바꿔 실행할 때:

```bash
cd /home/ionlab/ccc_nsoran/policy
CFG_FILE=./config/config-file.json go run ./cmd/policy
```

호스트는 `ricplt-influxdb.ricplt`를 풀지 못한다. 호스트 실행 전에는 `influxUrl`을 도달 가능한 주소로 바꾼다.

단위 테스트:

```bash
cd /home/ionlab/ccc_nsoran/policy && go test ./...
cd /home/ionlab/ccc_nsoran/ccc && go test ./payload
```

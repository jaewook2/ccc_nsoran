# CCC xApp

kpimon-go와 같은 순서로 배포한다. ChartMuseum이 `8090`에 떠 있고 `CHART_REPO_URL=http://0.0.0.0:8090`인 상태에서, 이 디렉터리에서 실행한다.

```bash
cd ccc_nsoran/ccc
docker build --no-cache -t example.com:80/ccc:1.0.0 .
docker save example.com:80/ccc:1.0.0 -o ccc_1_0_0.tar
ctr -n k8s.io images import ccc_1_0_0.tar
ctr -n k8s.io images list | grep ccc

export CHART_REPO_URL=http://0.0.0.0:8090
dms_cli onboard ./config/config-file.json ./config/schema.json
dms_cli install ccc 1.0.0 ricxapp
```

`1.0.0`은 차트 버전이고 이미지 태그도 같다. 이미지 참조는 `example.com:80/ccc:1.0.0`이다. 태그를 바꾸면 descriptor의 `image.tag`도 같이 바꾸고, containerd에 그 이름으로 import해야 한다.

외부 명령은 클러스터 안에서 다음 Service로 보낸다.

```bash
grpcurl -plaintext -d '{"cellId":"3","asmMode":4}' \
  service-ricxapp-ccc-grpc-server.ricxapp:7778 ccc.MsgComm/SendCccControl
```

Helm이 `/opt/ric/config/config-file.json`을 마운트하고, 프로세스는 `CFG_FILE`로 그 파일을 읽는다. RMR 데이터 포트 이름은 `rmrdata`다.

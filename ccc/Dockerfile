FROM nexus3.o-ran-sc.org:10002/o-ran-sc/bldr-ubuntu18-c-go:1.9.0 AS cccbuild

ENV PATH=/opt/go/1.14/bin:$PATH
ENV GOPATH=/go
ENV GOBIN=/go/bin

ARG RMRVERSION=4.8.3
ARG RMRLIBURL=https://packagecloud.io/o-ran-sc/release/packages/debian/stretch/rmr_${RMRVERSION}_amd64.deb/download.deb
ARG RMRDEVURL=https://packagecloud.io/o-ran-sc/release/packages/debian/stretch/rmr-dev_${RMRVERSION}_amd64.deb/download.deb
RUN wget --content-disposition ${RMRLIBURL} && dpkg -i rmr_${RMRVERSION}_amd64.deb
RUN wget --content-disposition ${RMRDEVURL} && dpkg -i rmr-dev_${RMRVERSION}_amd64.deb
RUN rm -f rmr_${RMRVERSION}_amd64.deb rmr-dev_${RMRVERSION}_amd64.deb

ARG XAPPFRAMEVERSION=v0.8.3
WORKDIR /go/src/gerrit.o-ran-sc.org/r/ric-plt
RUN git clone -b ${XAPPFRAMEVERSION} "https://gerrit.o-ran-sc.org/r/ric-plt/xapp-frame"
RUN cd xapp-frame && \
    GO111MODULE=on go mod vendor -v && \
    cp -r vendor/* /go/src/ && \
    rm -rf vendor

WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY control ./control
COPY payload ./payload
COPY protocol ./protocol
COPY e2ap ./e2ap

RUN cd e2ap && \
    gcc -c -fPIC -Iheaders/ lib/*.c wrapper.c && \
    gcc *.o -shared -o libe2apwrapper.so && \
    cp libe2apwrapper.so /usr/local/lib/ && \
    mkdir -p /usr/local/include/e2ap && \
    cp wrapper.h headers/*.h /usr/local/include/e2ap && \
    ldconfig

RUN GO111MODULE=on go build -o ccc ./cmd/ccc.go

FROM ubuntu:18.04
ENV CFG_FILE=/opt/ric/config/config-file.json
ENV RMR_SEED_RT=/opt/routes.txt
ENV RMR_SRC_ID=service-ricxapp-ccc-rmr.ricxapp:4560
ENV LD_LIBRARY_PATH=/usr/local/lib
COPY --from=cccbuild /usr/local/lib /usr/local/lib
RUN ldconfig
WORKDIR /opt/ccc
COPY --from=cccbuild /src/ccc .
COPY config/config-file.json /opt/ric/config/config-file.json
COPY routes.txt /opt/routes.txt
CMD ["./ccc"]

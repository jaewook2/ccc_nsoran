FROM nexus3.o-ran-sc.org:10002/o-ran-sc/bldr-ubuntu18-c-go:1.9.0 AS build
WORKDIR /src
COPY . .
ENV GO111MODULE=on
RUN go build -o /out/policy ./cmd/policy

FROM ubuntu:18.04
COPY --from=build /out/policy /usr/local/bin/policy
COPY config/config-file.json /opt/ric/config/config-file.json
ENV CFG_FILE=/opt/ric/config/config-file.json
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/policy"]

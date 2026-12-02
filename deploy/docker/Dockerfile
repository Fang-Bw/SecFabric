FROM node:22.17.1-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24.4-alpine AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist/ ./internal/webui/dist/
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
RUN go build -trimpath -ldflags "-s -w -X github.com/JimWen/secfabric/cmd.Version=${VERSION} -X github.com/JimWen/secfabric/cmd.Commit=${COMMIT} -X github.com/JimWen/secfabric/cmd.BuildTime=${BUILD_TIME}" -o /out/secfabric . \
    && mkdir /out/data \
    && sed 's|DataDir: ./data|DataDir: /data|' internal/app/restful/etc/secfabric.yaml > /out/secfabric.yaml

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/secfabric /secfabric
COPY --from=build /out/secfabric.yaml /etc/secfabric/secfabric.yaml
COPY --from=build --chown=65532:65532 /out/data/ /data/
COPY --from=build /src/LICENSE /src/NOTICE /licenses/
COPY --from=build /src/tools/licenses/go-inventory.json /licenses/go-inventory.json
COPY --from=build /src/tools/licenses/texts/ /licenses/texts/
COPY --from=build /src/docs/licenses/ /licenses/dependencies/
WORKDIR /data
USER 65532:65532
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 CMD ["/secfabric", "healthcheck"]
ENTRYPOINT ["/secfabric"]
CMD ["serve", "--config", "/etc/secfabric/secfabric.yaml"]

ARG GOLANG_VERSION="1.24.6"
ARG ALPINE_VERSION="latest"

# ------------------
FROM golang:${GOLANG_VERSION}-alpine${ALPINE_VERSION} as builder

WORKDIR /gateway

COPY . .
COPY .env ../

RUN go mod tidy
RUN export GO_ENV=production && GOFLAGS=-mod=mod GOOS=linux GOARCH=amd64 go build -o bin/gateway cmd/main.go

# ------------------
FROM builder as tester

COPY --from=builder . .

RUN export GO_ENV=test && go test -v ./...

# ------------------
FROM builder as runner

COPY --from=builder . /bin
COPY --from=builder .env ./

EXPOSE 10101

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:64333/health/ || exit 1

CMD [ "./gateway" ]

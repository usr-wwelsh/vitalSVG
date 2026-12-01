FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /vitalsvg .
RUN mkdir /data

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /vitalsvg /vitalsvg
COPY --from=builder --chown=65532:65532 /data /data
USER 65532:65532
ENV VITALSVG_PORT=9100 VITALSVG_DATA_DIR=/data
EXPOSE 9100
VOLUME /data
ENTRYPOINT ["/vitalsvg"]

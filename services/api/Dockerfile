FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -o /out/atlas .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/atlas /atlas
RUN adduser -D -H atlas && chown atlas /atlas
USER atlas
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD wget -qO- http://127.0.0.1:8090/healthz | grep -q ok
ENTRYPOINT ["/atlas"]

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . ./
RUN go build -o /out/atlas .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/atlas /atlas
EXPOSE 8090
USER nonroot
ENTRYPOINT ["/atlas"]

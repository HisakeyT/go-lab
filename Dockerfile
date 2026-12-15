FROM golang:1.27.0 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/go-lab ./cmd/go-lab

FROM scratch
COPY --from=build /out/go-lab /go-lab
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/go-lab"]

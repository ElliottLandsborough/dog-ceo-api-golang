FROM public.ecr.aws/docker/library/golang:1.27 as builder

WORKDIR /go/src

COPY go.mod go.sum ./
RUN go mod download

COPY app ./app/
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-w -s" -tags lambda.norpc -o ../bin/function ./app/controllers/api

FROM public.ecr.aws/lambda/provided:al2 as runtime

COPY --from=builder /go/bin/function ./function

ENTRYPOINT [ "./function" ]

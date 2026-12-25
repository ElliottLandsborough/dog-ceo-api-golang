# Builds the function as a Lambda container image, as an alternative to the
# zip that template.yaml deploys. The Go build runs on the build machine's
# own platform and cross-compiles for the target, e.g.
#   docker buildx build --platform linux/arm64 -t dog-ceo-api-golang .
FROM --platform=$BUILDPLATFORM public.ecr.aws/docker/library/golang:1.27 AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /go/src

COPY go.mod go.sum ./
RUN go mod download

COPY app ./app/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -tags lambda.norpc -o /go/bin/bootstrap ./app/controllers/api

FROM public.ecr.aws/lambda/provided:al2023 AS runtime

COPY --from=builder /go/bin/bootstrap ./bootstrap

ENTRYPOINT [ "./bootstrap" ]

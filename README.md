# dog.ceo golang lambda function

[![CircleCI](https://dl.circleci.com/status-badge/img/circleci/AE794oGvVf6X3TA8Q3K9s/bYUpPd4Cc9ATboVrnJhRf/tree/main.svg?style=svg&circle-token=f466b05680041172041bf3f65dd74246cdbb49d1)](https://dl.circleci.com/status-badge/redirect/circleci/AE794oGvVf6X3TA8Q3K9s/bYUpPd4Cc9ATboVrnJhRf/tree/main)
[![codecov](https://codecov.io/gh/ElliottLandsborough/dog-ceo-api-golang/branch/main/graph/badge.svg)](https://codecov.io/gh/ElliottLandsborough/dog-ceo-api-golang)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go](https://img.shields.io/badge/Go-1.27-success.svg)](https://go.dev/)
[![AWS Lambda](https://img.shields.io/badge/AWS-Lambda-orange.svg)](https://aws.amazon.com/lambda/)
[![Codacy Badge](https://app.codacy.com/project/badge/Grade/40c5e0b1db42449b91e0a4a0f5a0dcdf)](https://app.codacy.com/gh/ElliottLandsborough/dog-ceo-api-golang/dashboard?utm_source=gh&utm_medium=referral&utm_content=&utm_campaign=Badge_grade)

The [dog.ceo API](https://dog.ceo/dog-api/) written in Go, as one AWS Lambda
function behind API Gateway.

dog.ceo itself runs the Rust API. This version answers the same routes with
the same JSON, error messages and headers, so either can stand in for the
other; the routes are listed in the
[dog-ceo-api readme](https://github.com/ElliottLandsborough/dog-ceo-api).
The one route it leaves out is `/stats`, which only the Rust API has.

[Old version in node](https://github.com/ElliottLandsborough/dog-ceo-api-node).

## How it works

- `app/controllers/api` is the Lambda entry point. One function serves
  every route.
- `app/libraries/api` matches the request path to a route and builds the
  response. Unknown paths get `{"status":"error","message":"Not found","code":404}`,
  and methods other than GET, HEAD and OPTIONS get a JSON 405.
- `app/libraries/index` lists the image bucket and groups the images by
  breed. A warm Lambda keeps that list for 15 minutes, so new images show
  up within that time. If a refresh fails, the previous list is kept.
- Image keys must look like `breed/file.jpg` or `breed-subbreed/file.jpg`
  (also `.jpeg`), with lowercase letters only in the breed names. Other keys
  are ignored.
- `app/libraries/breed` has the rules for breed names (letters only, any
  case, at most 64 characters) and `{count}` values (digits only, otherwise
  1; at most 1000 images).
- `app/libraries/response` builds the JSON and sets the headers.

The function reads these environment variables, which `template.yaml` sets
from its parameters:

| Variable | Default in template.yaml | Meaning |
| --- | --- | --- |
| `IMAGE_BUCKET_NAME` | `dog-ceo-stanford-files` | The S3 bucket of breed images |
| `BUCKET_REGION` | `eu-west-1` | The bucket's region |
| `CDN_DOMAIN_PREFIX` | `https://images.dog.ceo/breeds/` | Put in front of each key to make the image URL |

## Requirements

- [Go](https://go.dev/dl/) 1.27 or later (the version is set in `go.mod`)
- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
  and Docker, to run the API locally or deploy it
- AWS credentials, to run locally against the real bucket or deploy

## Quick start

```shell
git clone git@github.com:ElliottLandsborough/dog-ceo-api-golang.git
cd dog-ceo-api-golang
make deps
make build
make start
```

Then try http://127.0.0.1:3000/breeds/list/all.

## Make targets

| Target | What it does |
| --- | --- |
| `make deps` | Download the Go modules |
| `make lint` | Check formatting with `gofmt` and run `go vet` |
| `make test` | Run the tests with the race detector and write `coverage.txt` |
| `make compile` | Build `bin/api/bootstrap` for Linux on arm64 (`make GOARCH=amd64 compile` for x86) |
| `make build` | `lint`, `test`, then `compile` |
| `make start` | Run the API locally with `sam local start-api` |
| `make clean` | Delete `bin/api` |
| `make deploy` | Clean, lint, test, compile, then `sam deploy` to the dev stack |

## Testing

```shell
make test
```

The tests use only the standard library: `app/libraries/check` has small
assertion helpers, and `app/libraries/aws/awstest` is an in-memory S3 bucket
that pages like the real one. The handler tests cover every route, error and
method.

## Running locally

`make start` runs the function in Docker through SAM, using the template's
defaults and your AWS credentials to list the bucket. To use other values,
create `environment_variables.json` (it is gitignored) keyed by the
function's name in the template:

```json
{
  "api": {
    "IMAGE_BUCKET_NAME": "dog-ceo-stanford-files",
    "BUCKET_REGION": "eu-west-1",
    "CDN_DOMAIN_PREFIX": "https://images.dog.ceo/breeds/"
  }
}
```

and run `sam local start-api --env-vars environment_variables.json`.

## Deployment

```shell
make deploy
# or
make ENVIRONMENT=production deploy
```

This deploys the stack `dog-ceo-api-golang-dev-sam` (or `-prod-sam`),
uploading the code to an S3 bucket of the same name, which must already
exist. SAM creates the function's IAM role, which may only list the image
bucket. The API's URL is printed as the `ApiUrl` output.

### Container image

The `Dockerfile` builds the same function as a Lambda container image,
for deploying as an image instead of a zip:

```shell
docker buildx build --platform linux/arm64 -t dog-ceo-api-golang .
```

To try the image locally, run it through the Lambda emulator that the base
image includes and send it an API Gateway event:

```shell
docker run --rm -p 9000:8080 --entrypoint /usr/local/bin/aws-lambda-rie dog-ceo-api-golang ./bootstrap
curl -XPOST localhost:9000/2015-03-31/functions/function/invocations \
  -d '{"httpMethod":"GET","path":"/breeds/list/all"}'
```

## CI

GitHub Actions (`.github/workflows/go.yml`) and CircleCI
(`.circleci/config.yml`) both lint, test and compile on every push.
GitHub Actions also uploads the coverage to Codecov.

# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /sieve ./cmd/transpiler/

FROM apache/spark:3.5.1-python3

ARG SPARK_VERSION=3.5.1

USER root
RUN python3 -m pip install --no-cache-dir \
    pytest pytest-html \
    "delta-spark==3.1.0"

COPY --from=builder /sieve /usr/local/bin/sieve
COPY tests/e2e/ /app/e2e/

ENV PYTHONPATH=/opt/spark/python \
    PYSPARK_PYTHON=python3 \
    PYSPARK_SUBMIT_ARGS="--packages io.delta:delta-spark_2.12:3.1.0 pyspark-shell"

RUN python3 - <<'PY'
from pyspark.sql import SparkSession

spark = (
    SparkSession.builder.appName("sieve-e2e-image-cache")
    .master("local[1]")
    .config("spark.ui.enabled", "false")
    .getOrCreate()
)
spark.stop()
PY

CMD ["pytest", "-v", "/app/e2e/test_e2e.py", "--html=/app/e2e/report.html", "--self-contained-html"]

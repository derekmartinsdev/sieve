import hashlib
import subprocess
from concurrent.futures import ThreadPoolExecutor
from datetime import date, datetime
from decimal import Decimal
from pathlib import Path

import pytest
from pyspark.sql import SparkSession


E2E_DIR = Path("/app/e2e") if Path("/app/e2e").exists() else Path(__file__).resolve().parent
DATA_DIR = Path("/tmp/e2e_data")
PIPELINES_DIR = E2E_DIR / "pipelines"


@pytest.fixture(scope="session")
def spark():
    spark = (
        SparkSession.builder.appName("sieve-e2e")
        .master("local[1]")
        .config("spark.driver.memory", "512m")
        .config("spark.memory.fraction", "0.2")
        .config("spark.memory.storageFraction", "0")
        .config("spark.sql.shuffle.partitions", "1")
        .config("spark.default.parallelism", "1")
        .config("spark.sql.files.minPartitionNum", "1")
        .config("spark.sql.files.maxPartitionBytes", "1048576")
        .config("spark.ui.enabled", "false")
        .config("spark.sql.extensions", "io.delta.sql.DeltaSparkSessionExtension")
        .config("spark.sql.catalog.spark_catalog", "org.apache.spark.sql.delta.catalog.DeltaCatalog")
        .getOrCreate()
    )
    spark.sparkContext.setLogLevel("ERROR")
    yield spark
    spark.stop()


@pytest.fixture(scope="session", autouse=True)
def prepared_data(spark):
    DATA_DIR.mkdir(parents=True, exist_ok=True)

    position = spark.read.json(str(E2E_DIR / "fixtures" / "position.json"))
    trade = spark.read.json(str(E2E_DIR / "fixtures" / "trade.json"))

    position.write.format("delta").mode("overwrite").save(str(DATA_DIR / "position_delta"))
    trade.write.format("delta").mode("overwrite").save(str(DATA_DIR / "trade_delta"))
    position.write.mode("overwrite").parquet(str(DATA_DIR / "position"))
    trade.write.mode("overwrite").parquet(str(DATA_DIR / "trade"))

    return DATA_DIR


def run_sieve(pipeline_name, result_df_name, spark):
    pipeline = PIPELINES_DIR / pipeline_name
    output = DATA_DIR / f"{pipeline.stem}.py"

    subprocess.run(
        ["sieve", "-o", str(output), str(pipeline)],
        check=True,
        capture_output=True,
        text=True,
    )

    source = output.read_text()
    source = source.replace("s3a://prd_tables/", str(DATA_DIR) + "/")
    source = source.replace(
        'SparkSession.builder.appName("job").getOrCreate()',
        'SparkSession.builder.getOrCreate()',
    )
    output.write_text(source)

    namespace = {"SparkSession": SparkSession}
    exec(compile(source, str(output), "exec"), namespace)

    dataframe = namespace[result_df_name]
    rows = [normalize_row(row.asDict(recursive=True)) for row in dataframe.collect()]
    return {
        "schema": dataframe.schema.json(),
        "rows": rows,
    }


def rows_by(result, key):
    return {str(row[key]): row for row in result["rows"]}


def normalize_row(value):
    if isinstance(value, Decimal):
        return format(value, "f")
    if isinstance(value, datetime):
        return value.isoformat()
    if isinstance(value, date):
        return value.isoformat()
    if isinstance(value, dict):
        return {key: normalize_row(item) for key, item in value.items()}
    if isinstance(value, list):
        return [normalize_row(item) for item in value]
    return value


def verify_json_select_cast_alias(spark):
    result = run_sieve("01_select_cast.sieve", "df_position_select", spark)

    assert set(result["rows"][0]) == {
        "client_name",
        "client_id",
        "market_value",
        "position_date",
        "position_id",
    }
    assert "decimal(18,2)" in result["schema"].lower()
    assert "bigint" in result["schema"].lower() or '"type":"long"' in result["schema"].lower()
    assert "date" in result["schema"].lower()

    by_id = {str(row["client_id"]): row for row in result["rows"]}
    assert by_id["1001"]["client_name"] == "Alice"
    assert by_id["1001"]["market_value"] == "1234.56"
    assert by_id["1001"]["position_date"] == "2024-01-15"
    assert by_id["1002"]["market_value"] == "900.10"


def verify_json_explode_keeps_root_trade_id(spark):
    result = run_sieve("02_explode.sieve", "df_trade_explode", spark)

    assert "trade_id" in result["rows"][0]
    rows_101 = [row for row in result["rows"] if str(row["trade_id"]) == "101"]
    assert {row["reference"] for row in rows_101} == {"INV-1", "INV-2"}
    assert {row["total"] for row in rows_101} == {"126.00", "7.00"}, rows_101


def verify_inner_and_left_join_computed_column(spark):
    inner = run_sieve("03_join_computed.sieve", "df_inner_joined", spark)
    left = run_sieve("03_join_computed.sieve", "df_left_joined", spark)

    assert len(inner["rows"]) == 2
    by_trade = {str(row["trade_id"]): row for row in inner["rows"]}
    assert by_trade["101"]["party_name"] == "Alice Party"
    assert by_trade["101"]["total"] == "126.00"

    left_by_trade = {str(row["trade_id"]): row for row in left["rows"]}
    assert "104" in left_by_trade
    assert left_by_trade["104"]["party_name"] == "Dave Party"
    assert left_by_trade["104"]["quantity"] is None
    assert left_by_trade["104"]["total"] is None


def verify_transform_chain_and_delta_sink_partition(spark):
    result = run_sieve("04_transform_sink.sieve", "df_transform_sink", spark)

    by_category = {row["category"]: row for row in result["rows"]}
    assert hashlib.sha256("R$12,34".encode()).hexdigest() == by_category["A"]["normalized"]
    assert hashlib.sha256("R$0,00".encode()).hexdigest() == by_category["B"]["normalized"]
    assert hashlib.sha256("R$7,00".encode()).hexdigest() == by_category["C"]["normalized"]

    output = spark.read.format("delta").load(str(DATA_DIR / "transform_output"))
    assert set(output.columns) == {"category", "normalized"}
    assert len(output.collect()) == 3
    assert output.select("category").distinct().count() == 3
    assert (DATA_DIR / "transform_output" / "category=A").exists()

def verify_derived_casts_real_rows_and_schema(spark):
    result = run_sieve("05_derived_casts.sieve", "df_position_derived", spark)

    assert len(result["rows"]) == 3
    assert "decimal(18,2)" in result["schema"].lower()
    assert "decimal(18,4)" in result["schema"].lower()

    by_trade = {str(row["trade_id"]): row for row in result["rows"]}
    assert by_trade["101"]["quantity"] == "12.0000"
    assert by_trade["101"]["price"] == "10.5000"
    assert by_trade["101"]["total"] == "126.00"


def test_spark_pipeline_steps_run_concurrently(spark):
    checks = (
        verify_json_select_cast_alias,
        verify_json_explode_keeps_root_trade_id,
        verify_inner_and_left_join_computed_column,
        verify_transform_chain_and_delta_sink_partition,
        verify_derived_casts_real_rows_and_schema,
    )

    with ThreadPoolExecutor(max_workers=len(checks)) as executor:
        futures = [executor.submit(check, spark) for check in checks]
        for future in futures:
            future.result()


def test_missing_extracted_field_cli_returns_e105():
    completed = subprocess.run(
        ["sieve", "-o", str(DATA_DIR / "06_missing_extracted_field.py"),
         str(PIPELINES_DIR / "06_missing_extracted_field.sieve")],
        check=False,
        capture_output=True,
        text=True,
    )

    assert completed.returncode != 0
    assert "E105" in completed.stderr


def test_string_string_derivation_cli_returns_warning():
    completed = subprocess.run(
        ["sieve", "-o", str(DATA_DIR / "07_string_string_derivation.py"),
         str(PIPELINES_DIR / "07_string_string_derivation.sieve")],
        check=False,
        capture_output=True,
        text=True,
    )

    assert completed.returncode == 0
    assert "W201" in completed.stderr

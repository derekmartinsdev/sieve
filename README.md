# Sieve

**Stop wasting cluster time on dumb PySpark mistakes.**

Sieve catches data pipeline bugs before execution, with Rust-style diagnostics and compile-time feedback. Write shorter, easier-to-review definitions and transpile them into PySpark.

**Development status:** Sieve is under active development. Spark support is progressing well. Support for DuckDB, Athena, and other engines is planned next.

<div align="center">

[**Open the live demo**](https://derekmartinsdev.github.io/sieve/) · [Examples](https://derekmartinsdev.github.io/sieve/examples.html) · [Playground](https://derekmartinsdev.github.io/sieve/playground.html)

</div>

## 20 lines of Sieve vs. 100 lines of generated PySpark

<table>
<tr>
<th width="50%">Sieve DSL — 20 lines</th>
<th width="50%">Generated PySpark — 100+ lines</th>
</tr>
<tr>
<td>

```sieve
sales
    from s3
        bucket raw
        region us-east-1
        prefix trade
        format parquet

    extract
        json explode message.items array
            sku sku string
            quantity quantity bigint
            price price decimal(18,2)
            quantity * price total decimal(18,2)

    select
        sku
        quantity
        price
        total

    to s3
        bucket processed
        prefix sales
        format delta
        mode overwrite
```

</td>
<td>

```python
from pyspark.sql import SparkSession
import pyspark.sql.functions as F

spark = (
    SparkSession.builder
    .appName("job")
    .getOrCreate()
)

df_sales = spark.read.format("parquet").load(
    "s3a://raw/trade"
)

df_sales = df_sales.withColumn(
    "items",
    F.explode(
        F.col("message.items")
    )
)

df_sales = df_sales.withColumn(
    "sku",
    F.col("items.sku").cast("string")
)

df_sales = df_sales.withColumn(
    "quantity",
    F.col("items.quantity").cast("bigint")
)

df_sales = df_sales.withColumn(
    "price",
    F.col("items.price").cast("decimal(18,2)")
)

df_sales = df_sales.withColumn(
    "total",
    (F.col("quantity") * F.col("price"))
    .cast("decimal(18,2)")
)

df_sales = df_sales.select(
    F.col("sku").alias("sku"),
    F.col("quantity").alias("quantity"),
    F.col("price").alias("price"),
    F.col("total").alias("total"),
)

df_sales.write.format("delta").mode("overwrite").save(
    "s3a://processed/sales"
)
```

</td>
</tr>
</table>

## Catch the bug before the cluster

Discover missing columns, derived fields, incompatible types, and duplicate aliases while compiling.

<p align="center">
  <img src="./docs/sieve-diagnostic.svg" alt="Sieve Rust-style diagnostic for a missing derived field" width="900">
</p>

```text
error[E105]: field used in a derived expression was not extracted
 --> trade.sieve:11:13
  |
11 | quantity * missing_price total decimal(18,2)
   |             ^^^^^^^^^^^^^
  |
  | hint: extract missing_price before the expression
```

## Why Sieve

Different engines should not force you to relearn data pipeline syntax.

Sieve aims to make this journey possible:

1. Flatten JSON and validate locally.
2. Prototype with DuckDB or local tooling.
3. Run the same intent on Spark today.
4. Eventually target Athena and more engines.

The compiler is modeled around Rust's directness: readable source, precise locations, helpful hints, and fail-fast diagnostics. It is not Rust, and this is not magic type-checking for remote data. It is a compiler that knows your declared pipeline and can catch mistakes before a cluster run.

## Project status

- [x] Spark/PySpark code generation
- [x] JSON select and explode
- [x] Joins and derived fields
- [x] Semantic validation
- [x] Rust-style diagnostics
- [x] Browser playground with WebAssembly
- [ ] Local DuckDB execution
- [ ] Athena support
- [ ] Additional engines

Sieve is in development. Spark support is already useful and actively improving. Local execution and Athena support come later.

## Development

```bash
make build
make test
make web
python3 -m http.server 4173 --directory web
```

Open `http://localhost:4173/playground.html`.

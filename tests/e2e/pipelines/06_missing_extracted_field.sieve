sales_missing
    from s3
        bucket prd_tables
        region us-east-1
        prefix trade
        format parquet

    extract
        json explode message.perAcquisition array
            quantity quantity string
            quantity * missing_price total decimal(18,2)

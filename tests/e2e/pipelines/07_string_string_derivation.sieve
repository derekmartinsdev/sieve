sales_strings
    from s3
        bucket prd_tables
        region us-east-1
        prefix trade
        format parquet

    extract
        json explode message.perAcquisition array
            quantity quantity string
            price price string
            quantity * price total decimal(18,2)

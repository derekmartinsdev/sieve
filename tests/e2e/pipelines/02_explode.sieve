trade_explode
    from s3
        bucket prd_tables
        region us-east-1
        prefix trade
        format parquet

    extract
        json explode message.perAcquisition array
            reference reference string
            quantity quantity bigint
            price price decimal(18,2)
            quantity * price total decimal(18,2)

    extract
        json select message
            tradeId trade_id bigint

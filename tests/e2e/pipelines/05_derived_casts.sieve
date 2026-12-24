position_derived
    from s3
        bucket prd_tables
        region us-east-1
        prefix position
        format parquet

    extract
        json select message
            tradeId trade_id bigint
            quantity quantity string
                | cast decimal(18,4)
            price price string
                | cast decimal(18,4)
            quantity * price total decimal(18,2)

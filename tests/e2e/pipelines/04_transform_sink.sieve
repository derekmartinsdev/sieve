transform_sink
    from s3
        bucket prd_tables
        region us-east-1
        prefix position_delta
        format delta

    extract
        json select message
            rawAmount raw_amount string
            category category string

    transform
        normalized = raw_amount
        | cast decimal(18,2)
        | default(0) decimal(18,2)
        | cast string
        | replace(".", ",")
        | prefix("R$")
        | hash()

    select
        category
        normalized string

    to s3
        bucket prd_tables
        region us-east-1
        prefix transform_output
        format delta
        mode overwrite
        partitioned by category

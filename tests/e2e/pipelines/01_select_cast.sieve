position_select
    from s3
        bucket prd_tables
        region us-east-1
        prefix position_delta
        format delta

    extract
        json select message
            client.name client_name string
            client.id client_id bigint
            marketValue market_value decimal(18,2)
            positionDate position_date date(YYYY-MM-DD)
            positionId position_id string

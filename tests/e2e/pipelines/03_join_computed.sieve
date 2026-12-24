trade_join
    from s3
        bucket prd_tables
        region us-east-1
        prefix trade_delta
        format delta

    extract
        json select message
            tradeId trade_id bigint
            party.name party_name string

position_join
    from s3
        bucket prd_tables
        region us-east-1
        prefix position
        format parquet

    extract
        json select message
            tradeId trade_id bigint
            quantity quantity bigint
            price price decimal(18,2)
            quantity * price total decimal(18,2)

inner_joined = trade_join /\ position_join -> trade_join.trade_id = position_join.trade_id
    select
        trade_join.trade_id trade_id
        trade_join.party_name party_name
        position_join.quantity quantity
        position_join.price price
        position_join.total total

left_joined = trade_join /\ position_join -> trade_join.trade_id = position_join.trade_id, left
    select
        trade_join.trade_id trade_id
        trade_join.party_name party_name
        position_join.quantity quantity
        position_join.price price
        position_join.total total

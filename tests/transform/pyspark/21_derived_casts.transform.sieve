// Positive derived expression with casts before multiplication
sales
    from s3
        bucket sales
        region us-east-1
        prefix line_items
        format delta

    extract
        json explode message.items array
            quantity quantity string
                | cast decimal(18,4)
            price price string
                | cast decimal(18,4)
            quantity * price total decimal(18,2)

    select
        total

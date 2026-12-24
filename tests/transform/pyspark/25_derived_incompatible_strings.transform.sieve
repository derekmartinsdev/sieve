// Negative derived expression with incompatible string operands
sales
    from s3
        bucket sales
        region us-east-1
        prefix line_items
        format delta

    extract
        json explode message.items array
            quantity quantity string
            price price string
            quantity * price total decimal(18,2)

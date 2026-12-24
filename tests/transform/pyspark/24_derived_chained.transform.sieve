// Positive chained derived expression
sales
    from s3
        bucket sales
        region us-east-1
        prefix line_items
        format delta

    extract
        json explode message.items array
            quantity quantity decimal(18,4)
            price price decimal(18,4)
            quantity * price subtotal decimal(18,4)
            subtotal * price total decimal(18,2)

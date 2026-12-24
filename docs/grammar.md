# Sieve Derivation Grammar

This document describes the syntax relevant to extraction and derivation.

## Extraction

```text
extract json <path>
    <source> <alias> <type>
    <source> <alias> <type>
        | cast <type>
```

- `source` identifies the JSON field or expression operand.
- `alias` declares the field name in the current extraction scope.
- `type` declares the field type.
- `| cast <type>` transforms the extracted field before later derivation.

Within a section without joins, references are names from the current extraction scope. Qualification is not required.

## Derived expressions

```text
<left> * <right> <alias> <result-type>
```

- `<left>` is the first operand.
- `<right>` is the second operand.
- `<alias>` is the result field name.
- `<result-type>` is the final declared and cast type.

The expression may reference only fields already declared by extraction or derived fields already created earlier in the same extraction scope.

## Example

```text
extract json message.items:
    quantity quantity string
        | cast decimal(18,4)
    price price decimal(18,4)
    quantity * price total decimal(18,2)

select
    total
```

The pre-casts produce numeric operands. The expression result is cast to `decimal(18,2)`.

## Joins

After a join, field references must use the table or section origin:

```text
trade.quantity * position.price total decimal(18,2)
```

Simple names are not resolved globally after joins. Wildcards are scoped by origin:

```text
select
    trade.*
    position.*
```

# Diagnostic Catalog

Diagnostics use English text and include stable codes, severity, source location, problem description, and hints where applicable.

## Errors

| Code | Severity | Meaning |
|---|---|---|
| E105 | Error | A field used in a derived expression was not extracted. |
| E106 | Error | A derived field alias duplicates an existing field alias or name. |
| E107 | Error | A derived field references a field declared later. |
| E108 | Error | The derived result type is invalid or unsupported. |

### E105

```text
error[E105]: field used in a derived expression was not extracted
 --> example.transform.sieve:1:1
  |
1 | quantity * price total decimal(18,2)
  | ^^^^^^^^
  |
  | field `quantity` is not defined in the current extraction scope
  | hint: extract it before the expression:
  |       quantity quantity decimal(18,4)
```

### E106

```text
error[E106]: derived field alias duplicates an existing field
```

### E107

```text
error[E107]: derived field uses a field defined later
```

### E108

```text
error[E108]: invalid derived result type
```

## Warnings

| Code | Severity | Meaning |
|---|---|---|
| W201 | Warning | Derived operands have incompatible source types. |
| W202 | Warning | A cast is redundant with the current field type. |

### W201

```text
warning[W201]: derived expression uses incompatible source types
 --> example.transform.sieve:4:5
  |
4 | quantity * price total decimal(18,2)
  | ^^^^^^^^^^^^^^^
  |
  | `quantity` and `price` are string fields
  | hint: cast both fields before the multiplication:
  |       quantity quantity decimal(18,4)
  |       price price decimal(18,4)
```

Warnings do not block code generation by default. An error blocks code generation and an output file must not be written.

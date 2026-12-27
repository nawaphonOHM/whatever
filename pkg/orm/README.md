# Typed ORM

`pkg/orm` provides provider-neutral typed CRUD, schema generation, named sqlbuilder callbacks, and expression helpers. Table fields must be exported and have a valid `db` tag; `db:"-"` excludes a field. `GetTableNameFor` receives the underlying struct type and should return a single identifier.

```go
type User struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func (*User) GetTableNameFor(reflect.Type) string { return "users" }

metadata, err := orm.NewTable(&User{}).
	PrimaryKey("ID").NotNull("Name").Index("ix_users_age", "Age").Build()
if err != nil {
	return err
}
repository, err := orm.NewRepository(executor, dialect, metadata)
if err != nil {
	return err
}
if err := repository.CreateSchema(ctx); err != nil {
	return err
}
```

`Build()` validates the pointer-to-struct type, table name, mapped fields, primary key, index names/fields, and every `Check`. Each check is called once with pointers to copies of all mapped `reflect.StructField` values; a false result returns `orm.ErrCheckFailed`.

`Repository` supports `Insert`, `FindByPK`, `FindAll`, `Update`, `Delete`, `RunQuery`, and `RunExec`. An integer primary key with value zero is omitted from inserts and populated using `RETURNING`; `FindByPK` returns `orm.ErrNotFound` when no record exists. Values are bound as arguments, and identifiers are quoted from validated metadata.

Named callbacks are registered with `Query`, `Update`, `Delete`, and `Insert`. They receive a prefilled, dialect-specific builder and runtime parameters, then return the built SQL and its argument slice. `RunExec` takes a kind (`orm.FunctionUpdate`, `orm.FunctionDelete`, or `orm.FunctionInsert`). Unknown names return `orm.ErrUnknownFunction`.

`orm.Expressions(metadata, dialect, &builder.Cond)` binds comparison and regex helpers to one table. Column and table references must belong to that metadata. Compose helper-created conditions with `And` or `Or`, then pass the result to `OhmWhere`; raw `sqlbuilder.WhereClause` values are not accepted, and values remain bound arguments.

```go
set := orm.Expressions(metadata, dialect, &builder.Cond)
condition := set.And(set.Equal1("age", "42"), set.Like1("name", regexp.MustCompile("^A")))
builder = set.OhmWhere(builder)(condition)
```

### Reflection cache

`Build()` inspects each model type once and stores its immutable field-to-column mapping in a process-wide cache. Rebuilding metadata for the same type reuses that mapping; CRUD, scanning, expressions, schema generation, and DDL read the cached result.

### DDL modes

`orm.ApplyDDL(ctx, provider, tables...)` applies the mode from `OHM9996_ORM_DDL_MODE` and returns a session. The variable is trimmed and case-insensitive; its default is `none`.

| Mode | Startup behavior |
|---|---|
| `none` | Do not inspect or modify the database. |
| `validate` | Compare declared columns, types, nullability, primary key, and indexes; report every mismatch at ERROR and exit abnormally. Extra database columns and indexes are ignored. |
| `update` | Add missing tables, columns, and indexes only. Applied statements and unfixable drift are logged at WARN; extra objects remain untouched. Missing `NOT NULL` columns are added nullable, with a warning. |
| `create` | Drop registered tables in reverse order with `CASCADE`, then create them in registration order. |
| `create-drop` | Same as `create`; on SIGINT/SIGTERM, drop the tables once and re-raise the signal. `Close(ctx)` also drops them once. |

```go
session, err := orm.ApplyDDL(ctx, provider, usersMetadata, ordersMetadata)
if err != nil {
	return err
}
defer session.Close(ctx)
```

Use `orm.ApplyDDLWithMode` to select a mode directly in code. `create` and `create-drop` delete existing data, and `create-drop` may drop tables while requests are still winding down; reserve them for development and tests, never production.

### Transactions and read batches

Every non-read repository operation runs inside a transaction. Use `orm.WithTransaction` to group related writes; the provider supplies a transaction-scoped context, and repository writes inside it use nested transactions/savepoints.

`orm.NewRepository` reads `OHM9996_ORM_READ_BATCH_SIZE`, defaulting to `20MB` (binary units). Values may be plain bytes or use `B`, `KB`/`KiB`, `MB`/`MiB`, or `GB`/`GiB`, case-insensitively. For explicit configuration, use `orm.NewRepositoryWithReadBatchSize` with a positive byte count.

`FindAllInBatches` and `RunQueryInBatches` stream slices whose estimated record memory reaches the configured limit. A single record larger than the limit is delivered as a one-record batch, and a handler error stops the query. There is no write batch size: each write remains transactional. Batch handlers run while the query is open, so work that performs additional writes needs another available provider connection.
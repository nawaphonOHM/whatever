# Typed ORM

`pkg/orm` provides typed PostgreSQL CRUD, schema generation, named sqlbuilder callbacks, and expression helpers. Table fields must be exported and have a valid `db` tag; `db:"-"` excludes a field. `GetTableNameFor` receives the underlying struct type and should return a single identifier.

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
client, err := orm.Connect(ctx)
if err != nil {
	return err
}
defer client.Close()
repository, err := orm.NewRepository(client, metadata)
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

`orm.Expressions(client, &builder.Cond)` provides bound comparison and regex helpers. `Like`/`NotLike` accept `*regexp.Regexp` and use PostgreSQL `~`/`!~` operators.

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
client, err := orm.Connect(ctx)
if err != nil {
	return err
}
defer client.Close()
session, err := orm.ApplyDDL(ctx, client, usersMetadata, ordersMetadata)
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

Connection settings use `OHM9996_POSTGRES_*`: `HOST` is required; defaults include `PORT=5432`, `SSL_MODE=prefer`, `CONNECT_TIMEOUT=10s`, `MAX_CONN_IDLE_TIME=10m`, `MAX_CONNS=10`, and `MIN_CONNS=0`. `DATABASE`, `USERNAME`, `PASSWORD`, and `APP_NAME` default to empty strings.

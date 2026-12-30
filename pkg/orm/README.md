# Typed ORM

`pkg/orm` provides provider-neutral typed CRUD, schema generation, named sqlbuilder callbacks, and expression helpers. Table fields must be exported and have a valid `db` tag; `db:"-"` excludes a field. `GetTableNameFor` receives the underlying struct type and may return `schema.table`; each identifier part is validated and quoted separately.

```go
type User struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func (*User) GetTableNameFor(reflect.Type) string { return "users" }

metadata, err := orm.NewTable(&User{}).
	PrimaryKey("ID").Identity("ID", orm.IdentityByDefault).
	NotNull("Name").Index("ix_users_age", "Age").Build()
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

Integer primary keys are not generated automatically. Declare generated values explicitly with `Identity(field, orm.IdentityAlways)` or `Identity(field, orm.IdentityByDefault)`; identities may also be non-PK integer fields. `Insert` never writes `GENERATED ALWAYS` fields and omits zero-valued by-default identities and defaulted columns, reading every omitted value back with `RETURNING`.

`Repository` supports `Insert`, `FindByKey`, `FindAll`, `Update`, `DeleteByKey`, `RunQuery`, and `RunExec`. `FindByKey` and `DeleteByKey` take a partly filled model containing every non-zero primary-key value; composite keys use the declared `PrimaryKey` order. `FindByKey` returns `orm.ErrNotFound` when no record exists. This replaces the former single-value `FindByPK`/`Delete` API. Values are bound as arguments, and identifiers are quoted from validated metadata.

### DDL metadata

The table builder can model richer schemas:

```go
metadata, err := orm.NewTable(&Loan{}).
	PrimaryKey("Year", "Month", "Day", "Number").PrimaryKeyName("loan_pk").
	ColumnType("Principal", "MONEY").Default("CreatedDate", "CURRENT_DATE").
	CheckConstraint("valid_date", "make_date(year, month, day) <= CURRENT_DATE").
	IndexWith("negative_value_uq", orm.IndexOptions{
		Unique: true, Where: "value < 0",
	}, "Value").
	Comment("loan records").ColumnComment("Principal", "loan principal").
	ConstraintComment("valid_date", "dates must not be in the future").Build()
```

`IndexOptions.Method` selects an index method such as `hash`; `Where` declares a partial-index predicate. `ColumnType`, `Default`, CHECK expressions, index methods, and predicates are trusted developer-supplied SQL fragments; values in CRUD queries remain bound. Comments are escaped by the dialect as SQL string literals. `Check` remains a Go-side metadata assertion and is separate from `CheckConstraint`.

Named callbacks are registered with `Query`, `Update`, `Delete`, and `Insert`. They receive a prefilled, dialect-specific builder and runtime parameters, then return the built SQL and its argument slice. `RunExec` takes a kind (`orm.FunctionUpdate`, `orm.FunctionDelete`, or `orm.FunctionInsert`). Unknown names return `orm.ErrUnknownFunction`.

`orm.Expressions(metadata, dialect, &builder.Cond)` binds comparison and regex helpers to one table. Column and table references must belong to that metadata. Compose helper-created conditions with `And` or `Or`, then pass the result to `OhmWhere`; raw builder WHERE clauses are not accepted, and values remain bound arguments. With PostgreSQL, pass `client.Dialect()`; `Like`/`NotLike` accept `*regexp.Regexp` and use the `~`/`!~` operators. Import `pkg/sqlbuilder` to create the builder and implement ORM callbacks without importing `huandu/go-sqlbuilder` directly.

```go
import (
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

builder := sqlbuilder.PostgreSQL.NewSelectBuilder()
builder.Select("id").From("users")
set := orm.Expressions(metadata, client.Dialect(), &builder.Cond)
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
| `validate` | Compare columns, types, nullability, identity mode, default presence, primary-key columns, CHECK names, index columns/uniqueness/method/predicate presence, and comments; report mismatches at ERROR and exit abnormally. Expression text and extra database objects are not compared. |
| `update` | Add missing tables, columns, CHECK constraints, indexes, and comments only. Applied statements and unfixable drift (including type, identity, default, and unsafe nullability changes) are logged at WARN; extra objects remain untouched. Missing `NOT NULL` columns are added nullable, with a warning. |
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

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

Connection settings use `OHM9996_POSTGRES_*`: `HOST` is required; defaults include `PORT=5432`, `SSL_MODE=prefer`, `CONNECT_TIMEOUT=10s`, `MAX_CONN_IDLE_TIME=10m`, `MAX_CONNS=10`, and `MIN_CONNS=0`. `DATABASE`, `USERNAME`, `PASSWORD`, and `APP_NAME` default to empty strings.
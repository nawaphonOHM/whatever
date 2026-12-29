package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

type Builder[T contracts.TypedTable] struct {
	instance           T
	uniqueKeys         map[contracts.IndexName][]string
	indexes            map[contracts.IndexName][]string
	indexOptions       map[contracts.IndexName]contracts.IndexOptions
	named              map[contracts.SqlFunctionName]namedFunctions
	primaryKeys        []string
	primaryKeyName     string
	identities         map[string]contracts.IdentityKind
	columnTypes        map[string]string
	defaults           map[string]string
	columnComments     map[string]string
	constraintComments map[string]string
	checkConstraints   map[string]string
	comment            string
	notNulls           []string
	checks             []contracts.Check
}

type namedFunctions struct {
	query  contracts.Query
	update contracts.Update
	delete contracts.Delete
	insert contracts.Insert
}

func NewBuilder[T contracts.TypedTable](instance T) *Builder[T] {
	return &Builder[T]{
		instance:           instance,
		uniqueKeys:         make(map[contracts.IndexName][]string),
		indexes:            make(map[contracts.IndexName][]string),
		indexOptions:       make(map[contracts.IndexName]contracts.IndexOptions),
		named:              make(map[contracts.SqlFunctionName]namedFunctions),
		identities:         make(map[string]contracts.IdentityKind),
		columnTypes:        make(map[string]string),
		defaults:           make(map[string]string),
		columnComments:     make(map[string]string),
		constraintComments: make(map[string]string),
		checkConstraints:   make(map[string]string),
	}
}

func (b *Builder[T]) NotNull(fields ...string) *Builder[T] {
	b.notNulls = append(b.notNulls, fields...)
	return b
}

func (b *Builder[T]) Check(check contracts.Check) *Builder[T] {
	if check != nil {
		b.checks = append(b.checks, check)
	}
	return b
}

//go:generate ../bin/go-enum --noparse --sql

package example

// ENUM(
// A,
// B,
// C
// D
// E
// ).
type UnparsedSqlValues uint8

// ENUM(
// A,
// B,
// C
// D
// E
// ).
type UnparsedSqlString string

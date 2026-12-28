//go:generate ../bin/go-enum --len --iter --values --names

package example

// IterPriority is a numeric example enum with --len and --iter enabled.
// ENUM(
// _,
// low,
// medium = 10,
// high
// )
type IterPriority int

// IterMode is a string example enum with --len and --iter enabled.
// ENUM(
// _,
// fast,
// balanced = standard,
// thorough
// )
type IterMode string

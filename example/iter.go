//go:generate ../bin/go-enum --len --values --names

package example

// IterPriority is a numeric example enum with default Iter() and opt-in --len enabled.
// ENUM(
// _,
// low,
// medium = 10,
// high
// )
type IterPriority int

// IterMode is a string example enum with default Iter() and opt-in --len enabled.
// ENUM(
// _,
// fast,
// balanced = standard,
// thorough
// )
type IterMode string

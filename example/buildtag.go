//go:build example

//go:generate ../bin/go-enum -b example

package example

// BuildTagMode is an example enum generated with a build tag.
// ENUM(
// Alpha,
// Beta,
// Gamma
// )
type BuildTagMode int

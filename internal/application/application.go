// Package application owns Chameleon use cases.
package application

// ProductName is the canonical Chameleon product name.
const ProductName = "chameleon"

// Identity is the product identity presented by the CLI.
type Identity struct {
	Product string
	Version string
	Source  string
}

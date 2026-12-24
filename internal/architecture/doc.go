// Package architecture guards the structure of the module. Its tests declare
// which package may import which, so every dependency runs from an algorithm
// down to the contract, and list every symbol the public packages export, so
// the surface of the library changes only on purpose. It is test support: it
// holds no production code beyond this file, and only a _test.go file imports
// it.
package architecture

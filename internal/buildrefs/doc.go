// Package buildrefs validates that a Build's references (Keyboard,
// Switches, ECParts, KeycapKits, Artisans) name resources the caller owns,
// that its Plate and PCB are ones its keyboard has, and that it lists the
// part kind its build type takes.
package buildrefs

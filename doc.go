// Package ocpp21types implements the datatypes, the enumerations and the
// primitive datatypes of OCPP 2.1 Edition 2, Part 2 (Specification), with
// the errata sheet 2026-09, and the validation rules that the spec states
// for them.
//
// The package is in development: the types arrive in the next releases.
//
// # Scope
//
// The package holds only the types of Part 2. Messages and the rules of
// their fields belong to a message library, and JSON encoding (Part 4,
// OCPP-J) belongs to a transport library. OCPP 1.6 and OCPP 2.0.1 have
// their own libraries.
//
// # Design
//
// Each class is built by one constructor, New<Class>(<Class>Fields), that
// checks the rules of its section and returns an immutable value. Each
// enumeration is a string type with typed constants, an IsValid method, a
// String method and a Parse<Type> function. A constructor reports each rule
// that the input breaks as an error; the package never panics, logs or
// exits.
//
// Every class has an optional CustomData field. Part 2 leaves customData out
// of its field tables, but "A CustomData element exists as an optional
// element in the JSON schemas of all types" (Part 2, DataTransfer, section 1).
//
// The package uses only the Go standard library.
package ocpp21types

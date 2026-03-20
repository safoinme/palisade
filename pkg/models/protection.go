package models

// ProtectionState describes how strongly Palisade is enforcing routing for the
// current execution path.
type ProtectionState string

const (
	ProtectionStateProtected          ProtectionState = "protected"
	ProtectionStatePartiallyProtected ProtectionState = "partially_protected"
	ProtectionStateUnprotected        ProtectionState = "unprotected"
)

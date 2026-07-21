package gateway

// handler.go is the HTTP handler layer for the gateway.
// All business logic is delegated to internal service handlers.
// This file exists to satisfy package requirements — actual handler
// implementations live in internal/{user,order}/handler/.
//
// Stub handlers and legacy direct implementations have been migrated
// to the service-specific handler packages (Phase 1).
//
// Remaining stubs for Phase 2+ services live inline in router.go.

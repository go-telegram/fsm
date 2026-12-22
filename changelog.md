# Changelog

## v0.3.0 (2026-12-22)

### Breaking changes

- `FSM` and `New` now take key and value types, e.g. `fsm.New[string, any](initial, callbacks)`.
- `Transition` takes a `context.Context` as its first argument. Callbacks now have the signature `func(context.Context, ...any) error`. If a callback needs the FSM, capture it in a closure or use a method on your application.
- `Transition`, `Reset` and `Set` return errors. `Current` returns `(StateID, error)` and `Get` returns `(V, error)`. Replace the old `Get` boolean check with `errors.Is(err, fsm.ErrNoUserData)` for missing data in the default store.
- `MarshalJSON` and `UnmarshalJSON` were removed. Use custom storage for persistence.

### Features and fixes

- Added `WithUserStateStorage` and `WithDataStorage` for custom stores. Both default to in-memory maps.
- Added `Delete` to remove individual data keys.
- `Current` returns the initial state without writing to storage, so a first lookup cannot overwrite a concurrent transition.
- The default data store distinguishes missing or deleted keys from stored zero values.

## v0.2.0 (2024-12-24)

- added `Set` and `Get` methods

## v0.1.0 (2024-11-08)

- initial release

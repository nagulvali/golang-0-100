# Error handling kata

## Description

- Master Go's error handling patterns and best practices.
- Use errors.New for simple errors and custom error types.
- Use fmt.Errorf with %w verb for error wrapping.
- Use errors.Is and errors.As for error inspection.

## Acceptance Criteria

- Defines at least 1 custom error type (implementing error interface)
- Uses errors.New for basic error creation
- Uses fmt.Errorf with %w verb to wrap errors with context
- Demonstrates sentinel errors (predefined error values)
- Uses errors.Is() to check for specific error types
- Uses errors.As() to extract wrapped error details
- Proper error propagation through function calls (not silent failures)
- Error messages are descriptive and include context
- Handles errors at appropriate levels (not catching all errors)
- Clear example showing error chain (original → intermediate → final)

## Concepts

- [ ] error interface
- [ ] errors.New
- [ ] custom error types
- [ ] sentinel errors
- [ ] fmt.Errorf with %w
- [ ] errors.Is
- [ ] errors.As
- [ ] error wrapping

## Notes

[Add your learnings here as you work through this project]

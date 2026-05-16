# User registry

## Description

- Build a user management system combining structs and interfaces.
- Use embedding to compose functionality.
- Understand promoted fields and promoted methods.
- Implement authentication interface satisfied by different user roles.

## Acceptance Criteria

- Defines User struct with: ID, Name, Email, CreatedAt
- Defines Authenticator interface with Login() and Logout() methods
- Implements at least 2 user roles: Admin, RegularUser (embedding User)
- Promoted fields are accessible without explicit struct name
- Promoted methods work on embedded types correctly
- Registry can store multiple user types in single collection (interface slice)
- Can authenticate users with role-specific behavior
- Admin has elevated privileges shown through different interface implementation
- Demonstrates embedding benefits over inheritance
- No redundant code - embedding eliminates duplication

## Concepts

- [ ] struct embedding
- [ ] promoted fields
- [ ] promoted methods
- [ ] interface composition
- [ ] embedding vs inheritance
- [ ] multiple types in interface slice

## Notes

[Add your learnings here as you work through this project]

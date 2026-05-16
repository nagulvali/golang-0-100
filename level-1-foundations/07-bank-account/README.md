# Bank account

## Description

- Implement a bank account with deposit/withdraw operations using methods.
- Understand pointer receivers vs value receivers.
- Implement the constructor pattern for safe initialization.
- Use method sets and encapsulation for data protection.

## Acceptance Criteria

- Defines Account struct with fields: AccountNumber, Owner, Balance
- Constructor function NewAccount() initializes account safely
- Deposit method (pointer receiver) adds funds correctly
- Withdraw method (pointer receiver) removes funds, returns error if insufficient
- GetBalance method (value receiver) returns current balance
- Prevents negative balance (withdraw validation)
- All mutations use pointer receivers; queries use value receivers
- Clear methods exist for Deposit, Withdraw, GetBalance, Transfer
- Transfer method moves funds between accounts atomically
- Method receivers are correctly chosen (tests show understanding)

## Concepts

- [ ] method definition
- [ ] pointer receivers
- [ ] value receivers
- [ ] constructor pattern
- [ ] encapsulation
- [ ] method sets
- [ ] receiver choice

## Notes

[Add your learnings here as you work through this project]

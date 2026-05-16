# Hello world and variables

## Description

- Write a program that declares and uses variables of different types.
- Print values to the console using fmt package.
- Use type inference, explicit types, and constants.
- Understand Go's zero values and the iota enumeration pattern.

## Acceptance Criteria

- Program compiles without errors and runs successfully
- Prints hello world message to console
- Declares and uses at least 3 different variable types (int, string, bool, float64)
- Uses both explicit type declaration and type inference
- Defines at least 2 constants using const keyword
- Uses iota for at least one enumerated value
- go fmt and go vet pass without warnings

## Concepts

- [ ] basic types
- [ ] zero values
- [ ] type inference
- [ ] fmt package
- [ ] constants
- [ ] iota
- [ ] var vs const

---

# Notes

## types

- golang types
  - Basic Types: Numbers, Strings, Booleans, etc.
  - Aggregate Types: Arrays, Structs,
  - Reference Types: Pointers, Slices, Maps, Functions, Channels
  - Interface Type

### Basic Types

#### Numbers

- Numbers are devided into three sub-categories that are
  - integers
  - floating pointe numbers
  - complex numbers
- Integers:
  - In go language both signed and un-signed integers available in four different sizes.
  - The signed int represented by `int` and unsigned integer represented by `uint`
  - Possible arithmetic operations: Addition, Substraction, Multiplication, Divion, Reminder.
  - Below table shows integers sizes
    ![](screenshots/2026-05-14-02-31-23.png)
- Floating Point Numbers:
  - In go floating point numbers are devided into two categories based on size.
    - float32
    - float64
  - Possible Arighmetic Operations: Addition, Substraction, Multiplication, Divion.
  - Three literal syles available
    - Decimal (3.15)
    - Exponential (12e5 or 3E10)
    - Mixed (13.16e12)
  - Below table shows floating point numbers data types based on size
    ![](screenshots/2026-05-14-02-35-43.png)
- Complex Numbers:
  - The complex numbes are categorized in to two types based on size
    - complex64
    - complex128
  - Float numbers `float32` and `float64` are also both part of complex numbers.
  - The in-built `complex` function creates a complex number from its imaginary and real part.
  - And in-built `imaginary` and `real` function extract those parts.
  - Below image shows complex numbers based on size
    ![](screenshots/2026-05-14-02-40-51.png)

#### Booleans

- The boolean data type represents only one bit of information either true or false.
- The values of type boolean are not converted implicitly or explicitly to any other type.

#### Strings

- The string data type represents a sequence of Unicode code points
  - A Unicode code point is a unique numerical value assigned to every character, symbol, or emoji in the Unicode standard.
  - There are over 1.1 million possible code points ranging from U+0000 to U+10FFFF
  - The letter A has the code point U+0041 (which is number 65 in decimal)
- Or in other words, we can say a string is a sequence of immutable bytes, means once a string is created you cannot change that string.
- A string may contain arbitrary data, including bytes with zero value in the human-readable form.
- Strings can be concatenated using plus(+) operator.

```
Character
   ↓
Uniode code point
   ↓
UTF-8 encoding
   ↓
Bytes stored in Go string
```

- rune = unicode code point

```
s := "A"  // Character
U+0041    // Unicode codepoint
65        // UTF-8 Encoded Bytes -> this is stored in memory
```

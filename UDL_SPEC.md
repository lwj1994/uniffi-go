# UDL (Uniform Definition Language) Specification

## Overview

UDL is an interface definition language inspired by WebIDL, designed to define language-agnostic APIs that can be automatically bound to multiple programming languages.

## File Structure

A UDL file consists of:
- **One** `namespace` declaration (required)
- Zero or more type definitions (Dictionary, Enum, Error, Interface)
- Functions can be defined inside the namespace

```webidl
namespace my_library {
    // Functions defined here
};

// Type definitions outside namespace
```

## Namespace

Every UDL file must have exactly one namespace declaration:

```webidl
namespace calculator {
    i64 add(i64 a, i64 b);
    i64 subtract(i64 a, i64 b);
};
```

**Rules:**
- Namespace name must be a valid identifier
- Functions are declared inside the namespace block
- Namespace name is used for code generation (package names, module names, etc.)

## Primitive Types

### Integer Types
- `i8`, `i16`, `i32`, `i64` - Signed integers
- `u8`, `u16`, `u32`, `u64` - Unsigned integers

### Floating Point Types
- `f32` - 32-bit floating point
- `f64` - 64-bit floating point

### Other Primitives
- `boolean` - Boolean value (true/false)
- `string` - UTF-8 encoded string
- `bytes` - Byte array
- `void` - No return value (for functions/methods)

**Example:**
```webidl
namespace primitives {
    void log(string message);
    boolean is_valid(i32 value);
    f64 calculate(f32 x, f32 y);
};
```

## Complex Types

### Optional Types

Use `?` suffix to mark a type as optional (nullable):

```webidl
namespace optional_example {
    string? get_name(i64 user_id);  // Returns string or null
    void update(string? nickname);  // Accepts string or null
};
```

### Sequence Types

Use `sequence<T>` for ordered collections:

```webidl
namespace sequence_example {
    sequence<string> get_tags();
    i32 sum(sequence<i32> numbers);
};
```

### Map Types

Use `record<K, V>` for key-value mappings:

```webidl
namespace map_example {
    record<string, i64> get_scores();
    void save_config(record<string, string> settings);
};
```

### Nested Complex Types

Complex types can be nested:

```webidl
namespace nested_example {
    sequence<string?> get_nullable_list();
    record<string, sequence<i32>> get_grouped_data();
    sequence<record<string, i64>>? get_optional_records();
};
```

## Functions

Functions are declared inside the namespace block:

```webidl
namespace calculator {
    // Basic function
    i64 add(i64 a, i64 b);
    
    // Function with no parameters
    string get_version();
    
    // Function with no return value
    void initialize();
    
    // Function that throws error
    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};
```

**Function Rules:**
- Function name must be a valid identifier
- Parameters are comma-separated
- Return type comes first, followed by function name
- Use `void` for functions that don't return a value

## Attributes

Attributes modify the behavior of definitions. They are written in square brackets `[Attribute]`.

### `[Throws=ErrorType]`

Indicates that a function or method can throw an error:

```webidl
namespace banking {
    [Throws=TransferError]
    void transfer(i64 from, i64 to, f64 amount);
};

[Error]
enum TransferError {
    "InsufficientFunds",
    "AccountNotFound",
    "InvalidAmount",
};
```

### `[Error]`

Marks an enum as an error type:

```webidl
[Error]
enum DatabaseError {
    "ConnectionFailed",
    "QueryFailed",
    "NotFound",
};
```

**Error Rules:**
- Must be applied to an `enum`
- Variants are string literals
- Used with `[Throws=ErrorType]` attribute

### `[Callback]`

Marks an interface as a callback interface (implemented by foreign code):

```webidl
namespace logger {
    void set_logger(LoggerCallback logger);
    void log_message(string message);
};

[Callback]
interface LoggerCallback {
    void on_log(string message, i64 timestamp);
};
```

**Callback Rules:**
- Applied to `interface` definitions
- Callback interfaces are implemented by the foreign (calling) language
- Regular interfaces are implemented by the host (Go) language
- Callbacks typically only have methods, no constructors

## Dictionary (Records/Structs)

Dictionaries define structured data types with named fields:

```webidl
dictionary User {
    i64 id;
    string name;
    string? email;      // Optional field
    i32 age;
};

dictionary Post {
    i64 id;
    string title;
    string content;
    User author;        // Nested dictionary
    sequence<string> tags;
};
```

**Dictionary Rules:**
- Fields are declared as: `type field_name;`
- Fields can be primitive types, custom types, or complex types
- All fields are required unless marked with `?`
- No methods, only data fields

## Enum

Enums define a set of named variants:

```webidl
enum Status {
    "Pending",
    "Active",
    "Completed",
    "Cancelled",
};

enum LogLevel {
    "Debug",
    "Info",
    "Warning",
    "Error",
};
```

**Enum Rules:**
- Variants are string literals in double quotes
- Comma-separated list
- Can be used as error types with `[Error]` attribute
- Simple enums (no associated data in this implementation)

## Interface

Interfaces define objects with methods:

```webidl
interface Calculator {
    // Constructor
    constructor(string name);
    
    // Methods
    i64 add(i64 a, i64 b);
    i64 subtract(i64 a, i64 b);
    
    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
    
    string get_name();
};

[Error]
enum ArithmeticError {
    "DivideByZero",
};
```

**Interface Rules:**
- Can have **one** `constructor()` (optional)
- Can have multiple methods
- Methods follow the same syntax as functions
- Methods can throw errors using `[Throws=ErrorType]`
- Regular interfaces represent objects implemented in Go
- Mark with `[Callback]` for interfaces implemented in foreign language

### Callback Interface Example

```webidl
[Callback]
interface EventHandler {
    void on_data(bytes data);
    boolean on_error(string error_message);
};

namespace events {
    void register_handler(EventHandler handler);
    void trigger_event(bytes data);
};
```

## Complete Example

```webidl
namespace todo_app {
    // Initialize the app
    void init(string db_path);
    
    // Get all todos
    sequence<Todo> get_all_todos();
    
    // Create a new todo
    i64 create_todo(string title, Priority priority);
    
    // Update todo status
    [Throws=TodoError]
    void update_status(i64 id, Status status);
    
    // Delete a todo
    [Throws=TodoError]
    void delete_todo(i64 id);
    
    // Set callback for changes
    void set_change_listener(ChangeListener listener);
};

dictionary Todo {
    i64 id;
    string title;
    string? description;
    Status status;
    Priority priority;
    i64 created_at;
    i64? completed_at;
};

enum Status {
    "Pending",
    "InProgress",
    "Completed",
};

enum Priority {
    "Low",
    "Medium",
    "High",
};

[Error]
enum TodoError {
    "NotFound",
    "InvalidId",
    "DatabaseError",
};

[Callback]
interface ChangeListener {
    void on_todo_changed(i64 todo_id);
    void on_todo_deleted(i64 todo_id);
};
```

## Code Generation

When you run `uniffi-go` or `uniffi-bindgen-dart` with a UDL file:

```bash
# Generate Go scaffolding
uniffi-go -udl todo_app.udl -out gen/todo_app.gen.go

# Generate Dart bindings
uniffi-bindgen-dart -udl todo_app.udl -out lib/todo_app.gen.dart
```

The generator will create:
- **Go**: C-compatible bridge code (scaffolding)
- **Dart**: FFI bindings to call the Go code

## Best Practices

1. **Naming Conventions**
   - Use `snake_case` for function, method, and field names
   - Use `PascalCase` for type names (Dictionary, Enum, Interface)
   - Namespace names should be lowercase, single word preferred

2. **Error Handling**
   - Define specific error types for different error categories
   - Use `[Throws=ErrorType]` for operations that can fail
   - Keep error variants descriptive

3. **Type Design**
   - Use dictionaries for structured data
   - Use interfaces for objects with behavior
   - Use callbacks for foreign-implemented interfaces
   - Keep the API surface focused and minimal

4. **Documentation**
   - While UDL doesn't support comments in the current implementation, maintain separate API documentation
   - Use descriptive names for clarity

## Limitations (Current Implementation)

- No generic types (beyond built-in `sequence<T>` and `record<K,V>`)
- No enum variants with associated data
- No default values for dictionary fields or function parameters
- Comments are not parsed (though the parser may ignore them)
- Constructor can only have one implementation (no overloading)
- No inheritance or traits for interfaces

## Reference

Based on [Mozilla UniFFI](https://mozilla.github.io/uniffi-rs/) WebIDL syntax with adaptations for Go.

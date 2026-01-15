# dart-binding

Dart bindings generator for [uniffi-go](https://github.com/aspect-build/uniffi-go).

## Features

- 🎯 **Dart FFI Bindings** - Generate Dart FFI code from UDL
- 📦 **Runtime Library** - Dart package with FFI helpers
- 🔄 **Type Conversion** - Automatic type mapping Go ↔ Dart

## Installation

```bash
go install github.com/aspect-build/dart-binding/cmd/uniffi-bindgen-dart@latest
```

## Usage

```bash
uniffi-bindgen-dart -udl calculator.udl -out lib/calculator.gen.dart
```

## Generated Code Example

From UDL:
```webidl
namespace calculator {
    i64 add(i64 a, i64 b);

    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};
```

Generated Dart:
```dart
class Calculator {
  static int add(int a, int b) {
    return _add(a, b);
  }

  static int divide(int a, int b) {
    return checkResult(_divide(a, b));
  }
}
```

## Dart Runtime Library

Add the runtime library to your `pubspec.yaml`:

```yaml
dependencies:
  dart_uniffi_go:
    path: path/to/dart-binding/dart_uniffi_go
```

The runtime library provides:
- `FfiResult`, `FfiBuffer` - FFI structures
- `loadLibrary()` - Cross-platform library loading
- `checkResult()` - Error handling
- `boolFromFfi()`, `boolToFfi()` - Type converters

## Project Structure

```
dart-binding/
├── cmd/uniffi-bindgen-dart/   # CLI tool
├── generator/                  # Dart code generator
├── dart_uniffi_go/            # Dart runtime library
│   ├── lib/
│   │   ├── uniffi_go.dart
│   │   └── src/
│   │       ├── ffi_types.dart
│   │       ├── library_loader.dart
│   │       └── converters.dart
└── example/                   # Example project
```

## Type Mapping

| UDL Type | Dart Type |
|----------|-----------|
| `i8/i16/i32/i64` | `int` |
| `u8/u16/u32/u64` | `int` |
| `f32/f64` | `double` |
| `boolean` | `bool` |
| `string` | `String` |
| `T?` | `T?` |
| `sequence<T>` | `List<T>` |

## License

MIT

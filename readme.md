# uniffi-go

A multi-language bindings generator for Go, inspired by [Mozilla's uniffi-rs](https://github.com/mozilla/uniffi-rs).

## Features

- 📝 **UDL Parser** - Parse UniFFI Definition Language files
- 🔧 **Go Scaffolding** - Generate CGO bridge code
- 🔌 **Binding Interface** - Extensible interface for language bindings

## Project Structure

```
uniffi-go/
├── cmd/uniffi-go/              # CLI: UDL 解析 + Go scaffolding
├── pkg/
│   ├── ast/                    # AST 类型定义
│   ├── parser/                 # UDL 词法/语法分析器
│   ├── binding/                # 绑定生成器接口
│   └── generator/golang/       # Go scaffolding 生成器
│
├── dart-binding/               # Dart 绑定模块
│   ├── cmd/uniffi-bindgen-dart/
│   ├── generator/              # Dart 代码生成器
│   ├── dart_uniffi_go/         # Dart 运行时库
│   └── example/                # 示例项目
└── uniffi-go/                  # 重命名后的核心逻辑目录
```

## Installation

```bash
# Go scaffolding generator
go install github.com/aspect-build/uniffi-go/cmd/uniffi-go@latest

# Dart bindings generator
go install github.com/aspect-build/uniffi-go/dart-binding/cmd/uniffi-bindgen-dart@latest
```

## Usage

### Parse UDL

```bash
uniffi-go -udl calculator.udl
```

### Generate Go Scaffolding

```bash
uniffi-go -udl calculator.udl -out gen/calculator.gen.go
```

### Generate Dart Bindings

```bash
uniffi-bindgen-dart -udl calculator.udl -out lib/calculator.gen.dart
```

## UDL Example

```webidl
namespace calculator {
    i64 add(i64 a, i64 b);

    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};

[Error]
enum ArithmeticError {
    "DivideByZero",
};
```

## Language Bindings

| Language | Directory | Status |
|----------|-----------|--------|
| Go | `pkg/generator/golang/` | ✅ |
| Dart | `dart-binding/` | ✅ |
| Kotlin | - | 🔜 |
| Swift | - | 🔜 |

## References

- https://github.com/mozilla/uniffi-rs
- https://github.com/csnewman/flutter-go-bridge

## License

MIT

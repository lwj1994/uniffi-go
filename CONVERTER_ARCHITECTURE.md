# Binding Converter 架构设计

## 设计理念

采用**模块化 Converter 架构**，将类型转换逻辑拆分成独立的、可组合的转换器，每个转换器负责一种特定类型的转换。

## 目录结构

```
uniffi-go/
├── pkg/
│   ├── ast/                    # AST 定义（语言无关）
│   ├── parser/                 # UDL 解析器（语言无关）
│   └── binding/                # 基础 Converter 接口定义（语言无关）
│       └── converter.go        # TypeConverter, EnumConverter, CallbackConverter 等接口
│
├── dart-binding/
│   ├── converter/              # Dart 具体实现
│   │   ├── primitive_converter.go   # 基础类型转换
│   │   ├── enum_converter.go        # 枚举转换
│   │   ├── struct_converter.go      # 结构体转换
│   │   ├── callback_converter.go    # Callback 转换
│   │   ├── interface_converter.go   # Interface 转换
│   │   └── utils.go                 # 工具函数
│   └── generator/              # Dart 代码生成器
│       └── generator.go
│
└── (未来可添加其他语言的 binding)
    └── kotlin-binding/
        └── converter/          # Kotlin 具体实现
            ├── primitive_converter.go
            ├── enum_converter.go
            └── ...
```

## 核心接口设计

### 1. 基础接口 (`pkg/binding/converter.go`)

```go
// TypeConverter - 最基础的类型转换器接口
type TypeConverter interface {
    CanConvert(t ast.Type) bool           // 判断能否处理该类型
    TargetType(t ast.Type) string         // 返回目标语言类型
    FfiType(t ast.Type) string            // 返回 FFI 类型
    ConvertToFfi(t ast.Type, varName string) string   // 生成转换为 FFI 的代码
    ConvertFromFfi(t ast.Type, varName string) string // 生成从 FFI 转换的代码
}
```

### 2. 专门化接口

每种特殊类型都有自己的专门接口，继承自 `TypeConverter`：

```go
// EnumConverter - 枚举转换器
type EnumConverter interface {
    TypeConverter
    GenerateEnumDefinition(enum *ast.Enum) string
}

// ErrorConverter - 错误枚举转换器
type ErrorConverter interface {
    TypeConverter
    GenerateErrorDefinition(err *ast.Error) string
}

// StructConverter - 结构体转换器
type StructConverter interface {
    TypeConverter
    GenerateStructDefinition(dict *ast.Dictionary) string
}

// CallbackConverter - Callback 转换器
type CallbackConverter interface {
    TypeConverter
    GenerateCallbackDefinition(iface *ast.Interface) string
    GenerateCallbackRegistry(iface *ast.Interface) string
}

// InterfaceConverter - Interface 转换器
type InterfaceConverter interface {
    TypeConverter
    GenerateInterfaceDefinition(iface *ast.Interface) string
    GenerateConstructor(iface *ast.Interface) string
    GenerateMethod(iface *ast.Interface, method *ast.Method) string
}

// FunctionConverter - 函数转换器
type FunctionConverter interface {
    GenerateFunctionSignature(fn *ast.Function) string
    GenerateFunctionBody(fn *ast.Function) string
    GenerateFfiBinding(fn *ast.Function) string
}
```

### 3. Converter 注册机制

```go
type ConverterRegistry struct {
    converters []TypeConverter
}

func (r *ConverterRegistry) Register(converter TypeConverter)
func (r *ConverterRegistry) FindConverter(t ast.Type) TypeConverter
func (r *ConverterRegistry) TargetType(t ast.Type) string
func (r *ConverterRegistry) FfiType(t ast.Type) string
func (r *ConverterRegistry) ConvertToFfi(t ast.Type, varName string) string
func (r *ConverterRegistry) ConvertFromFfi(t ast.Type, varName string) string
```

## Converter 责任划分

### PrimitiveConverter
- **负责**: 基础类型 (int, bool, string, double 等)
- **示例**: `int` → `Int64`, `String` → `Pointer<Utf8>`

### EnumConverter
- **负责**: 枚举类型
- **生成**: 
  - Dart enum 定义
  - enum ↔ int 的转换代码

### ErrorConverter
- **负责**: 错误枚举类型
- **生成**:
  - 错误枚举定义
  - 异常类定义

### StructConverter
- **负责**: 结构体/Dictionary 类型
- **生成**:
  - Dart class 定义
  - 序列化/反序列化代码

### CallbackConverter
- **负责**: Callback interface
- **生成**:
  - 抽象类定义
  - Registry 单例类
  - 注册/注销方法

### InterfaceConverter
- **负责**: 对象 interface
- **生成**:
  - Interface 定义
  - 构造函数
  - 方法实现

### FunctionConverter
- **负责**: 顶层函数
- **生成**:
  - FFI 函数绑定
  - 公开 API 方法

## 工作流程

### 1. 初始化阶段

```go
// 创建 registry
registry := binding.NewConverterRegistry()

// 注册各种 converter（按优先级顺序）
registry.Register(NewPrimitiveConverter())
registry.Register(NewEnumConverter(schema))
registry.Register(NewStructConverter(schema))
registry.Register(NewCallbackConverter(registry))
// ...
```

### 2. 类型转换阶段

```go
// 查找合适的 converter
converter := registry.FindConverter(someType)
if converter != nil {
    dartType := converter.TargetType(someType)
    ffiType := converter.FfiType(someType)
    // ...
}
```

### 3. 代码生成阶段

```go
// 使用专门的 converter 生成代码
if enumConv, ok := converter.(binding.EnumConverter); ok {
    code := enumConv.GenerateEnumDefinition(enum)
}
```

## 优势

### ✅ **关注点分离**
- 每个 converter 只负责一种类型
- 易于理解和维护

### ✅ **可扩展性**
- 添加新类型：只需实现新的 converter
- 添加新语言：在对应目录下实现 converter

### ✅ **可组合性**
- Converter 之间可以互相引用
- 例如 CallbackConverter 可以使用 registry 来转换方法参数类型

### ✅ **可测试性**
- 每个 converter 可以独立测试
- Mock 机制简单

### ✅ **语言无关的接口**
- `pkg/binding` 定义的接口完全语言无关
- 具体语言实现放在各自的目录下

## 示例：添加新的 Converter

### 1. 定义接口 (在 pkg/binding/converter.go)

```go
type OptionalConverter interface {
    TypeConverter
    GenerateNullCheck(t ast.Type, varName string) string
}
```

### 2. 实现 (在 dart-binding/converter/)

```go
type OptionalConverter struct {
    registry *binding.ConverterRegistry
}

func (c *OptionalConverter) CanConvert(t ast.Type) bool {
    return t.Optional
}

func (c *OptionalConverter) TargetType(t ast.Type) string {
    inner := t
    inner.Optional = false
    return c.registry.TargetType(inner) + "?"
}

// ... 其他方法实现
```

### 3. 注册

```go
registry.Register(NewOptionalConverter(registry))
```

## 与现有代码的关系

当前实现中，`dart-binding/generator/generator.go` 包含了大量的类型转换逻辑。

**重构方向**：
1. ✅ 将类型转换逻辑抽取到各个 converter
2. ✅ Generator 只负责组装和调用 converter
3. ✅ 模板中使用 converter 提供的方法

## 未来扩展

### 支持更多语言

```
uniffi-go/
├── dart-binding/converter/      # Dart 实现
├── kotlin-binding/converter/    # Kotlin 实现
├── swift-binding/converter/     # Swift 实现
└── python-binding/converter/    # Python 实现
```

每个语言的 converter 目录结构相同：
- primitive_converter.go
- enum_converter.go
- struct_converter.go
- callback_converter.go
- ...

### 支持更多类型

- `OptionalConverter` - 处理可选类型
- `SequenceConverter` - 处理列表类型
- `MapConverter` - 处理 Map 类型
- `UnionConverter` - 处理联合类型（未来）

## 总结

这种模块化的 Converter 架构具有良好的：
- **清晰性**: 职责明确，易于理解
- **扩展性**: 添加新类型或语言容易
- **可维护性**: 独立的模块易于修改和测试
- **复用性**: 基础接口可以被所有语言binding复用

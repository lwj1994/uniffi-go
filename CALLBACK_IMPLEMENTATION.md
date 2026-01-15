# Callback Interface 实现文档

## 概述

本文档说明了 go-uniffi 项目中 Dart callback interface 的完善实现。Callback interface 允许 Dart 代码实现接口，并将其传递给 Go 代码进行调用。

## 实现的功能

### 1. AST 支持

在 `pkg/ast/types.go` 中为 Interface 添加了 `IsCallback` 字段：

```go
type Interface struct {
    Name        string
    Constructor *Constructor
    Methods     []*Method
    IsCallback  bool // True if this is a callback interface
}
```

### 2. Parser 支持

在 `pkg/parser/parser.go` 中添加了对 `[Callback]` 属性的解析支持：

```go
case TokenInterface:
    iface, err := p.parseInterface()
    if err != nil {
        return nil, err
    }
    // Check if it's a callback interface
    if containsAttribute(attributes, "Callback") {
        iface.IsCallback = true
    }
    schema.Interfaces = append(schema.Interfaces, iface)
```

### 3. Dart Runtime 库增强

在 `dart-binding/dart_uniffi_go/lib/src/callback.dart` 中添加了：

- **更多 callback 类型定义**：
  - `VoidCallbackBool`、`VoidCallbackDouble`
  - `StringCallback`、`StringCallbackInt64`、`StringCallbackString`
  - `DoubleCallback`、`DoubleCallbackDouble`
  
- **更多 helper 函数**：
  - `createVoidCallbackBool()`
  - `createVoidCallbackDouble()`
  - `createInt64Callback()`
  - `createStringCallback()` 等
  - `createDoubleCallback()` 等

- **CallbackRegistry**：防止 callback 被 GC 回收的注册表机制

### 4. Dart 代码生成器

在 `dart-binding/generator/generator.go` 中添加了：

- 区分 callback interface 和普通 interface 的 helper 函数
- 为 callback interface 生成：
  - 抽象类定义
  - Registry 类用于管理 callback 实例
  - 注册和注销方法

生成的 Dart 代码示例：

```dart
/// Callback interface LoggerCallback
abstract class LoggerCallback {
  void onLog(String message, int timestamp);
}

/// Registry for LoggerCallback callbacks
class _LoggerCallbackRegistry {
  static final _LoggerCallbackRegistry _instance = _LoggerCallbackRegistry._();
  factory _LoggerCallbackRegistry() => _instance;
  _LoggerCallbackRegistry._();

  final Map<int, LoggerCallback> _callbacks = {};
  int _nextId = 0;

  int register(LoggerCallback callback) {
    final id = _nextId++;
    _callbacks[id] = callback;
    return id;
  }

  void unregister(int id) {
    _callbacks.remove(id);
  }

  LoggerCallback? get(int id) => _callbacks[id];
}

final _loggerCallbackRegistry = _LoggerCallbackRegistry();
```

### 5. Go 代码生成器

在 `pkg/generator/golang/generator.go` 中添加了：

- 区分 callback interface 和对象 interface
- 为 callback interface 生成：
  - Interface 定义
  - Registry map 和 handle 管理
  - `Register` 和 `Unregister` 函数

生成的 Go 代码示例：

```go
// LoggerCallback is a callback interface implemented by foreign code.
type LoggerCallback interface {
    OnLog(message string, timestamp int64)
}

// LoggerCallbackRegistry manages callback instances.
var loggerCallbackRegistry = make(map[uint64]LoggerCallback)
var loggerCallbackNextHandle uint64 = 1

// RegisterLoggerCallback registers a callback instance and returns a handle.
func RegisterLoggerCallback(callback LoggerCallback) uint64 {
    handle := loggerCallbackNextHandle
    loggerCallbackNextHandle++
    loggerCallbackRegistry[handle] = callback
    return handle
}

// UnregisterLoggerCallback removes a callback instance.
func UnregisterLoggerCallback(handle uint64) {
    delete(loggerCallbackRegistry, handle)
}
```

## 使用方法

### 1. 在 UDL 中定义 Callback Interface

```webidl
namespace example {
    void set_logger(LoggerCallback logger);
    void log_message(string message);
};

[Callback]
interface LoggerCallback {
    void on_log(string message, i64 timestamp);
};
```

注意：使用 `[Callback]` 属性标记 callback interface。

### 2. Dart 端实现

```dart
// 实现 callback interface
class MyLogger implements LoggerCallback {
  @override
  void onLog(String message, int timestamp) {
    print('[$timestamp] $message');
  }
}

// 使用
void main() {
  final logger = MyLogger();
  final id = _loggerCallbackRegistry.register(logger);
  
  // 传递给 Go 代码
  Example.setLogger(id); // 传递 handle
  
  // 使用完后注销
  _loggerCallbackRegistry.unregister(id);
}
```

### 3. Go 端使用

```go
func implSetLogger(handle uint64) {
    logger := loggerCallbackRegistry[handle]
    if logger != nil {
        // 调用 Dart 实现的方法
        logger.OnLog("Hello from Go!", time.Now().Unix())
    }
}

func implLogMessage(message string) {
    // 获取已注册的 logger 并调用
    for _, logger := range loggerCallbackRegistry {
        logger.OnLog(message, time.Now().Unix())
    }
}
```

## 支持的 Callback 类型

### Void 返回类型
- `VoidCallback` - 无参数
- `VoidCallbackInt64` - 单个 int64 参数
- `VoidCallbackInt64Int64` - 两个 int64 参数
- `VoidCallbackBool` - 单个 bool 参数
- `VoidCallbackDouble` - 单个 double 参数
- `VoidCallbackString` - 单个 string 参数

### Int64 返回类型
- `Int64Callback` - 无参数
- `Int64CallbackInt64` - 单个 int64 参数
- `Int64CallbackInt64Int64` - 两个 int64 参数

### String 返回类型
- `StringCallback` - 无参数
- `StringCallbackInt64` - 单个 int64 参数
- `StringCallbackString` - 单个 string 参数

### Double 返回类型
- `DoubleCallback` - 无参数
- `DoubleCallbackDouble` - 单个 double 参数

### Bool 返回类型
- `BoolCallbackInt64` - 单个 int64 参数，返回 bool

## 注意事项

1. **内存管理**：
   - Dart 端必须使用 `CallbackRegistry` 或生成的 registry 类来防止 callback 被 GC 回收
   - Go 端需要在不再使用时调用 `Unregister` 函数

2. **线程安全**：
   - 当前实现不是线程安全的，如果需要在多线程环境使用，需要添加同步机制

3. **Handle 管理**：
   - Callback 通过 uint64 handle 在 Go 和 Dart 之间传递
   - Handle 是单向递增的，不会重用

4. **Pointer 类型的 exceptionalReturn**：
   - 返回 `Pointer<Utf8>` 的 callback 不能指定 `exceptionalReturn`
   - 这是 Dart FFI 的限制

## 测试

已创建测试文件 `example_callback.udl` 来验证 callback interface 的解析和代码生成。

可以运行以下命令测试：

```bash
# 编译生成器
go build ./pkg/generator/golang
cd dart-binding && go build ./generator

# 分析 Dart 代码
cd dart-binding/dart_uniffi_go && dart analyze lib/src/callback.dart
```

## 下一步改进

1. **线程安全**：为 registry 添加 mutex 保护
2. **错误处理**：添加更完善的错误处理机制
3. **自动化测试**：添加单元测试和集成测试  
4. **文档**：添加更多使用示例和最佳实践
5. **性能优化**：考虑使用更高效的数据结构管理 callback

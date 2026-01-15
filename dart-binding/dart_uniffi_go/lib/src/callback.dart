import 'dart:ffi';
import 'package:ffi/ffi.dart';

/// Callback function types for FFI.
///
/// These typedefs define the signatures for callbacks that can be passed
/// from Dart to Go code.

// =============================================================================
// Void callbacks (no return value)
// =============================================================================

/// Callback with no arguments.
typedef VoidCallback = Void Function();
typedef VoidCallbackDart = void Function();

/// Callback with one int64 argument.
typedef VoidCallbackInt64 = Void Function(Int64);
typedef VoidCallbackInt64Dart = void Function(int);

/// Callback with two int64 arguments.
typedef VoidCallbackInt64Int64 = Void Function(Int64, Int64);
typedef VoidCallbackInt64Int64Dart = void Function(int, int);

/// Callback with one string argument (pointer).
typedef VoidCallbackString = Void Function(Pointer<Utf8>);
typedef VoidCallbackStringDart = void Function(Pointer<Utf8>);

/// Callback with one bool argument (as Int8).
typedef VoidCallbackBool = Void Function(Int8);
typedef VoidCallbackBoolDart = void Function(int);

/// Callback with one double argument.
typedef VoidCallbackDouble = Void Function(Double);
typedef VoidCallbackDoubleDart = void Function(double);

// =============================================================================
// Int64 returning callbacks
// =============================================================================

/// Callback returning int64 with no arguments.
typedef Int64Callback = Int64 Function();
typedef Int64CallbackDart = int Function();

/// Callback returning int64 with one int64 argument.
typedef Int64CallbackInt64 = Int64 Function(Int64);
typedef Int64CallbackInt64Dart = int Function(int);

/// Callback returning int64 with two int64 arguments.
typedef Int64CallbackInt64Int64 = Int64 Function(Int64, Int64);
typedef Int64CallbackInt64Int64Dart = int Function(int, int);

// =============================================================================
// String returning callbacks
// =============================================================================

/// Callback returning string (Pointer<Utf8>) with no arguments.
typedef StringCallback = Pointer<Utf8> Function();
typedef StringCallbackDart = Pointer<Utf8> Function();

/// Callback returning string with one int64 argument.
typedef StringCallbackInt64 = Pointer<Utf8> Function(Int64);
typedef StringCallbackInt64Dart = Pointer<Utf8> Function(int);

/// Callback returning string with one string argument.
typedef StringCallbackString = Pointer<Utf8> Function(Pointer<Utf8>);
typedef StringCallbackStringDart = Pointer<Utf8> Function(Pointer<Utf8>);

// =============================================================================
// Double returning callbacks
// =============================================================================

/// Callback returning double with no arguments.
typedef DoubleCallback = Double Function();
typedef DoubleCallbackDart = double Function();

/// Callback returning double with one double argument.
typedef DoubleCallbackDouble = Double Function(Double);
typedef DoubleCallbackDoubleDart = double Function(double);

// =============================================================================
// Bool returning callbacks
// =============================================================================

/// Callback returning bool (as Int8) with one int64 argument.
typedef BoolCallbackInt64 = Int8 Function(Int64);
typedef BoolCallbackInt64Dart = int Function(int);

// =============================================================================
// Callback registry for preventing garbage collection
// =============================================================================

/// Registry to prevent Dart callbacks from being garbage collected
/// while they are still registered with native code.
class CallbackRegistry {
  static final CallbackRegistry _instance = CallbackRegistry._();
  factory CallbackRegistry() => _instance;
  CallbackRegistry._();

  final Map<int, NativeCallable<dynamic>> _callbacks = {};
  int _nextId = 0;

  /// Registers a callback and returns its ID.
  /// The callback will not be garbage collected until [unregister] is called.
  int register<T extends Function>(NativeCallable<T> callback) {
    final id = _nextId++;
    _callbacks[id] = callback;
    return id;
  }

  /// Unregisters a callback by ID, allowing it to be garbage collected.
  void unregister(int id) {
    final callback = _callbacks.remove(id);
    callback?.close();
  }

  /// Unregisters all callbacks.
  void clear() {
    for (final callback in _callbacks.values) {
      callback.close();
    }
    _callbacks.clear();
  }

  /// Returns the number of registered callbacks.
  int get length => _callbacks.length;
}

/// Global callback registry instance.
final callbackRegistry = CallbackRegistry();

// =============================================================================
// Helper functions for creating native callbacks
// =============================================================================

/// Creates a native callback from a Dart void function with int64 arg.
/// Returns the NativeCallable that can be passed to native code.
///
/// IMPORTANT: The returned NativeCallable must be kept alive (not garbage
/// collected) for as long as the native code might call it. Use
/// [CallbackRegistry] to prevent premature garbage collection.
///
/// Example:
/// ```dart
/// void myCallback(int value) {
///   print('Called with: $value');
/// }
///
/// final callable = createVoidCallbackInt64(myCallback);
/// final id = callbackRegistry.register(callable);
/// final pointer = callable.nativeFunction;
///
/// // Pass pointer to native code...
///
/// // When done:
/// callbackRegistry.unregister(id);
/// ```
NativeCallable<VoidCallbackInt64> createVoidCallbackInt64(
  VoidCallbackInt64Dart callback,
) {
  return NativeCallable<VoidCallbackInt64>.listener(callback);
}

/// Creates a native callback for void function with two int64 args.
NativeCallable<VoidCallbackInt64Int64> createVoidCallbackInt64Int64(
  VoidCallbackInt64Int64Dart callback,
) {
  return NativeCallable<VoidCallbackInt64Int64>.listener(callback);
}

/// Creates a native callback for void function with bool argument.
NativeCallable<VoidCallbackBool> createVoidCallbackBool(
  VoidCallbackBoolDart callback,
) {
  return NativeCallable<VoidCallbackBool>.listener(callback);
}

/// Creates a native callback for void function with double argument.
NativeCallable<VoidCallbackDouble> createVoidCallbackDouble(
  VoidCallbackDoubleDart callback,
) {
  return NativeCallable<VoidCallbackDouble>.listener(callback);
}

/// Creates a native callback returning int64 with no arguments.
NativeCallable<Int64Callback> createInt64Callback(
  Int64CallbackDart callback,
) {
  return NativeCallable<Int64Callback>.isolateLocal(
    callback,
    exceptionalReturn: 0,
  );
}

/// Creates a native callback returning int64 with one int64 argument.
/// Uses isolateLocal which requires an exceptional return value.
NativeCallable<Int64CallbackInt64> createInt64CallbackInt64(
  Int64CallbackInt64Dart callback,
) {
  return NativeCallable<Int64CallbackInt64>.isolateLocal(
    callback,
    exceptionalReturn: 0,
  );
}

/// Creates a native callback returning int64 with two int64 arguments.
NativeCallable<Int64CallbackInt64Int64> createInt64CallbackInt64Int64(
  Int64CallbackInt64Int64Dart callback,
) {
  return NativeCallable<Int64CallbackInt64Int64>.isolateLocal(
    callback,
    exceptionalReturn: 0,
  );
}

/// Creates a native callback returning string (Pointer<Utf8>).
/// The returned pointer must be allocated with malloc and will be freed
/// by the caller.
NativeCallable<StringCallback> createStringCallback(
  StringCallbackDart callback,
) {
  return NativeCallable<StringCallback>.isolateLocal(callback);
}

/// Creates a native callback returning string with int64 argument.
NativeCallable<StringCallbackInt64> createStringCallbackInt64(
  StringCallbackInt64Dart callback,
) {
  return NativeCallable<StringCallbackInt64>.isolateLocal(callback);
}

/// Creates a native callback returning string with string argument.
NativeCallable<StringCallbackString> createStringCallbackString(
  StringCallbackStringDart callback,
) {
  return NativeCallable<StringCallbackString>.isolateLocal(callback);
}

/// Creates a native callback returning double.
NativeCallable<DoubleCallback> createDoubleCallback(
  DoubleCallbackDart callback,
) {
  return NativeCallable<DoubleCallback>.isolateLocal(
    callback,
    exceptionalReturn: 0.0,
  );
}

/// Creates a native callback returning double with double argument.
NativeCallable<DoubleCallbackDouble> createDoubleCallbackDouble(
  DoubleCallbackDoubleDart callback,
) {
  return NativeCallable<DoubleCallbackDouble>.isolateLocal(
    callback,
    exceptionalReturn: 0.0,
  );
}

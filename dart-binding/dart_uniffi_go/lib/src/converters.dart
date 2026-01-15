import 'dart:ffi';
import 'package:ffi/ffi.dart';

import 'ffi_types.dart';

/// Exception thrown when a uniffi-go function returns an error.
class UniffiException implements Exception {
  final String message;
  final int errorCode;

  UniffiException(this.message, this.errorCode);

  @override
  String toString() => 'UniffiException: $message (code: $errorCode)';
}

/// Checks an FfiResult and throws if it indicates an error.
/// Returns the value if successful.
int checkResult(FfiResult result) {
  if (result.isOk == 0) {
    final message = Utf8Pointer(result.errorMessage).toDartString();
    final code = result.errorCode;
    calloc.free(result.errorMessage);
    throw UniffiException(message, code);
  }
  return result.value;
}

/// Checks an FfiStringResult and throws if it indicates an error.
/// Returns the string value if successful.
String checkStringResult(FfiStringResult result) {
  if (result.isOk == 0) {
    final message = Utf8Pointer(result.errorMessage).toDartString();
    final code = result.errorCode;
    calloc.free(result.errorMessage);
    throw UniffiException(message, code);
  }
  final value = Utf8Pointer(result.value).toDartString();
  calloc.free(result.value);
  return value;
}

/// Converts a Dart bool to FFI int8.
int boolToFfi(bool value) => value ? 1 : 0;

/// Converts an FFI int8 to Dart bool.
bool boolFromFfi(int value) => value != 0;

/// Converts a Dart string to FFI Pointer<Utf8>.
/// Remember to free the pointer after use!
Pointer<Utf8> stringToFfi(String value) => value.toNativeUtf8();

/// Converts an FFI Pointer<Utf8> to Dart string.
/// Does NOT free the pointer.
String stringFromFfi(Pointer<Utf8> value) => value.toDartString();

/// Converts an FFI Pointer<Utf8> to Dart string and frees the pointer.
String stringFromFfiAndFree(Pointer<Utf8> value) {
  final result = value.toDartString();
  calloc.free(value);
  return result;
}

import 'dart:ffi';
import 'package:ffi/ffi.dart';

/// FFI buffer for passing byte arrays across the FFI boundary.
final class FfiBuffer extends Struct {
  external Pointer<Void> data;

  @Int64()
  external int len;

  @Int64()
  external int cap;
}

/// FFI result for functions that can throw errors.
final class FfiResult extends Struct {
  @Int8()
  external int isOk;

  @Uint64()
  external int value;

  external Pointer<Utf8> errorMessage;

  @Int32()
  external int errorCode;
}

/// FFI string result for functions returning strings that can throw.
final class FfiStringResult extends Struct {
  @Int8()
  external int isOk;

  external Pointer<Utf8> value;

  external Pointer<Utf8> errorMessage;

  @Int32()
  external int errorCode;
}

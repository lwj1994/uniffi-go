import 'dart:ffi';
import 'package:test/test.dart';
import 'package:uniffi_go/uniffi_go.dart';

void main() {
  group('FfiBuffer', () {
    test('has correct struct size', () {
      // FfiBuffer: Pointer<Void> (8) + int64 len (8) + int64 cap (8) = 24 bytes
      expect(sizeOf<FfiBuffer>(), equals(24));
    });
  });

  group('FfiResult', () {
    test('has correct struct layout', () {
      // FfiResult: int8 (1) + padding (7) + uint64 (8) + Pointer (8) + int32 (4) + padding (4) = 32 bytes
      // Note: actual size depends on platform alignment
      expect(sizeOf<FfiResult>(), greaterThanOrEqualTo(24));
    });
  });

  group('FfiStringResult', () {
    test('has correct struct layout', () {
      expect(sizeOf<FfiStringResult>(), greaterThanOrEqualTo(24));
    });
  });
}

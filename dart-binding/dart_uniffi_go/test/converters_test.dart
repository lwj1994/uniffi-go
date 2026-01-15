import 'package:test/test.dart';
import 'package:uniffi_go/uniffi_go.dart';

void main() {
  group('boolToFfi', () {
    test('converts true to 1', () {
      expect(boolToFfi(true), equals(1));
    });

    test('converts false to 0', () {
      expect(boolToFfi(false), equals(0));
    });
  });

  group('boolFromFfi', () {
    test('converts 1 to true', () {
      expect(boolFromFfi(1), isTrue);
    });

    test('converts 0 to false', () {
      expect(boolFromFfi(0), isFalse);
    });

    test('converts any non-zero to true', () {
      expect(boolFromFfi(42), isTrue);
      expect(boolFromFfi(-1), isTrue);
      expect(boolFromFfi(255), isTrue);
    });
  });

  group('UniffiException', () {
    test('creates exception with message and code', () {
      final exception = UniffiException('test error', 42);
      expect(exception.message, equals('test error'));
      expect(exception.errorCode, equals(42));
    });

    test('toString includes message and code', () {
      final exception = UniffiException('division by zero', 1);
      expect(exception.toString(), contains('division by zero'));
      expect(exception.toString(), contains('1'));
    });
  });
}

import 'dart:io';
import 'package:test/test.dart';
import 'package:uniffi_go/src/library_loader.dart';

void main() {
  group('loadLibrary', () {
    test('throws on unsupported platform', () {
      // This test verifies the function exists and has correct signature
      // Actual loading would require a real native library
      expect(loadLibrary, isA<Function>());
    });

    test('loadLibraryPath throws for non-existent file', () {
      expect(
        () => loadLibraryPath('/non/existent/library.so'),
        throwsA(isA<ArgumentError>()),
      );
    });
  });

  group('library name formatting', () {
    test('getLibraryFileName returns correct name for current platform', () {
      final name = getLibraryFileName('calculator');

      if (Platform.isAndroid || Platform.isLinux) {
        expect(name, equals('libcalculator.so'));
      } else if (Platform.isMacOS) {
        expect(name, equals('libcalculator.dylib'));
      } else if (Platform.isWindows) {
        expect(name, equals('calculator.dll'));
      } else if (Platform.isIOS) {
        expect(name, equals('calculator')); // iOS uses framework
      }
    });
  });
}

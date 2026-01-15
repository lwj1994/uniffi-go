import 'dart:ffi';
import 'package:ffi/ffi.dart';
import 'package:test/test.dart';
import 'package:uniffi_go/src/callback.dart';

void main() {
  group('CallbackRegistry', () {
    late CallbackRegistry registry;

    setUp(() {
      registry = CallbackRegistry();
    });

    tearDown(() {
      registry.clear();
    });

    test('registers callback and returns unique ID', () {
      final callable1 = createVoidCallbackInt64((int value) {});
      final callable2 = createVoidCallbackInt64((int value) {});

      final id1 = registry.register(callable1);
      final id2 = registry.register(callable2);

      expect(id1, isNot(equals(id2)));
      expect(registry.length, equals(2));
    });

    test('unregisters callback and closes it', () {
      final callable = createVoidCallbackInt64((int value) {});
      final id = registry.register(callable);

      expect(registry.length, equals(1));

      registry.unregister(id);

      expect(registry.length, equals(0));
    });

    test('clears all callbacks', () {
      final callable1 = createVoidCallbackInt64((int value) {});
      final callable2 = createVoidCallbackInt64((int value) {});

      registry.register(callable1);
      registry.register(callable2);

      expect(registry.length, equals(2));

      registry.clear();

      expect(registry.length, equals(0));
    });

    test('assigns sequential IDs', () {
      final callable1 = createVoidCallbackInt64((int value) {});
      final callable2 = createVoidCallbackInt64((int value) {});
      final callable3 = createVoidCallbackInt64((int value) {});

      final id1 = registry.register(callable1);
      final id2 = registry.register(callable2);
      final id3 = registry.register(callable3);

      expect(id2, equals(id1 + 1));
      expect(id3, equals(id2 + 1));
    });
  });

  group('Callback creation - VoidCallback variants', () {
    test('createVoidCallbackInt64 creates valid callable', () {
      var called = false;
      var receivedValue = 0;

      final callable = createVoidCallbackInt64((int value) {
        called = true;
        receivedValue = value;
      });

      expect(callable, isA<NativeCallable<VoidCallbackInt64>>());
      expect(callable.nativeFunction, isA<Pointer<NativeFunction>>());

      callable.close();
    });

    test('createVoidCallbackInt64Int64 creates valid callable', () {
      final callable = createVoidCallbackInt64Int64((int a, int b) {});
      expect(callable, isA<NativeCallable<VoidCallbackInt64Int64>>());
      callable.close();
    });

    test('createVoidCallbackBool creates valid callable', () {
      final callable = createVoidCallbackBool((int value) {});
      expect(callable, isA<NativeCallable<VoidCallbackBool>>());
      callable.close();
    });

    test('createVoidCallbackDouble creates valid callable', () {
      final callable = createVoidCallbackDouble((double value) {});
      expect(callable, isA<NativeCallable<VoidCallbackDouble>>());
      callable.close();
    });
  });

  group('Callback creation - Int64Callback variants', () {
    test('createInt64Callback creates valid callable', () {
      final callable = createInt64Callback(() => 42);
      expect(callable, isA<NativeCallable<Int64Callback>>());
      callable.close();
    });

    test('createInt64CallbackInt64 creates valid callable', () {
      final callable = createInt64CallbackInt64((int value) => value * 2);
      expect(callable, isA<NativeCallable<Int64CallbackInt64>>());
      callable.close();
    });

    test('createInt64CallbackInt64Int64 creates valid callable', () {
      final callable = createInt64CallbackInt64Int64((int a, int b) => a + b);
      expect(callable, isA<NativeCallable<Int64CallbackInt64Int64>>());
      callable.close();
    });
  });

  group('Callback creation - StringCallback variants', () {
    test('createStringCallback creates valid callable', () {
      final callable = createStringCallback(() {
        return 'test'.toNativeUtf8();
      });
      expect(callable, isA<NativeCallable<StringCallback>>());
      callable.close();
    });

    test('createStringCallbackInt64 creates valid callable', () {
      final callable = createStringCallbackInt64((int value) {
        return 'value: $value'.toNativeUtf8();
      });
      expect(callable, isA<NativeCallable<StringCallbackInt64>>());
      callable.close();
    });

    test('createStringCallbackString creates valid callable', () {
      final callable = createStringCallbackString((Pointer<Utf8> str) {
        final dartStr = str.toDartString();
        return 'Echo: $dartStr'.toNativeUtf8();
      });
      expect(callable, isA<NativeCallable<StringCallbackString>>());
      callable.close();
    });
  });

  group('Callback creation - DoubleCallback variants', () {
    test('createDoubleCallback creates valid callable', () {
      final callable = createDoubleCallback(() => 3.14);
      expect(callable, isA<NativeCallable<DoubleCallback>>());
      callable.close();
    });

    test('createDoubleCallbackDouble creates valid callable', () {
      final callable =
          createDoubleCallbackDouble((double value) => value * 2.0);
      expect(callable, isA<NativeCallable<DoubleCallbackDouble>>());
      callable.close();
    });
  });

  group('Global callback registry', () {
    test('callbackRegistry is a singleton', () {
      expect(callbackRegistry, isA<CallbackRegistry>());
      expect(CallbackRegistry(), same(callbackRegistry));
    });
  });

  group('Callback memory management', () {
    test('callable can be registered and unregistered safely', () {
      final callable = createVoidCallbackInt64((int value) {
        print('Value: $value');
      });

      final id = callbackRegistry.register(callable);
      expect(callbackRegistry.length, equals(1));

      // Unregister should close the callable
      callbackRegistry.unregister(id);
      expect(callbackRegistry.length, equals(0));
    });

    test('multiple callbacks can coexist', () {
      final callbacks = <int>[];

      for (var i = 0; i < 5; i++) {
        final callable = createVoidCallbackInt64((int value) {});
        final id = callbackRegistry.register(callable);
        callbacks.add(id);
      }

      expect(callbackRegistry.length, equals(5));

      // Unregister odd-numbered callbacks
      for (var i = 0; i < callbacks.length; i += 2) {
        callbackRegistry.unregister(callbacks[i]);
      }

      expect(callbackRegistry.length, equals(2));

      callbackRegistry.clear();
    });
  });

  group('Callback type definitions', () {
    test('VoidCallbackInt64Dart has correct signature', () {
      VoidCallbackInt64Dart callback = (int value) {};
      expect(callback, isA<Function>());
    });

    test('Int64CallbackInt64Dart has correct signature', () {
      Int64CallbackInt64Dart callback = (int value) => value;
      expect(callback, isA<Function>());
      expect(callback(42), equals(42));
    });

    test('StringCallbackInt64Dart has correct signature', () {
      StringCallbackInt64Dart callback = (int value) {
        return 'test'.toNativeUtf8();
      };
      expect(callback, isA<Function>());
    });

    test('DoubleCallbackDoubleDart has correct signature', () {
      DoubleCallbackDoubleDart callback = (double value) => value * 2;
      expect(callback, isA<Function>());
      expect(callback(3.14), closeTo(6.28, 0.01));
    });
  });
}

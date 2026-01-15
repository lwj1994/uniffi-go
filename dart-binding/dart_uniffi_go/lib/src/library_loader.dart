import 'dart:ffi';
import 'dart:io';

/// Loads the native library for the given name.
///
/// The library name should not include the platform-specific prefix or suffix.
/// For example, use "calculator" instead of "libcalculator.so".
DynamicLibrary loadLibrary(String name) {
  if (Platform.isAndroid) {
    return DynamicLibrary.open('lib$name.so');
  } else if (Platform.isIOS) {
    return DynamicLibrary.process();
  } else if (Platform.isMacOS) {
    return DynamicLibrary.open('lib$name.dylib');
  } else if (Platform.isLinux) {
    return DynamicLibrary.open('lib$name.so');
  } else if (Platform.isWindows) {
    return DynamicLibrary.open('$name.dll');
  }
  throw UnsupportedError('Unsupported platform: ${Platform.operatingSystem}');
}

/// Loads the native library from an explicit path.
DynamicLibrary loadLibraryPath(String path) {
  return DynamicLibrary.open(path);
}

/// Returns the platform-specific library filename for the given name.
///
/// Example: "calculator" -> "libcalculator.so" (Linux/Android)
String getLibraryFileName(String name) {
  if (Platform.isAndroid || Platform.isLinux) {
    return 'lib$name.so';
  } else if (Platform.isMacOS) {
    return 'lib$name.dylib';
  } else if (Platform.isWindows) {
    return '$name.dll';
  } else if (Platform.isIOS) {
    return name; // iOS uses framework
  }
  throw UnsupportedError('Unsupported platform: ${Platform.operatingSystem}');
}

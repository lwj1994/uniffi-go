import 'dart:io';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:uniffi_go/uniffi_go.dart';
import 'calculator.gen.dart';

void main() {
  // 在 macOS 调试模式下，如果动态库加载失败，手动指定源码路径
  if (Platform.isMacOS && kDebugMode) {
    _tryLoadMacLibrary();
  }
  runApp(const MyApp());
}

void _tryLoadMacLibrary() {
  // 尝试几个常见的开发路径
  final List<String> possiblePaths = [
    // 如果是从 scripts/sync-native.sh 跑完后的路径
    '${Directory.current.path}/macos/Libraries/libcalculator.dylib',
    // 如果是 flutter run 直接运行，当前目录可能是项目根目录
    '${Directory.current.path}/macos/libcalculator.dylib',
    // 如果是从 build 目录运行
    '${Directory.current.path}/build/macos/libcalculator.dylib',
    // 绝对路径（作为最后补丁）
    '/Users/luwenjie/Documents/GitHub/go-uniffi/dart-binding/flutter_example/macos/libcalculator.dylib',
  ];

  for (final path in possiblePaths) {
    if (File(path).existsSync()) {
      try {
        loadLibraryPath(path);
        debugPrint('Successfully pre-loaded library from: $path');
        return;
      } catch (e) {
        debugPrint('Failed to load from $path: $e');
      }
    }
  }
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'uniffi-go Flutter Example',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.deepPurple),
        useMaterial3: true,
      ),
      home: const MyHomePage(),
    );
  }
}

class MyHomePage extends StatefulWidget {
  const MyHomePage({super.key});

  @override
  State<MyHomePage> createState() => _MyHomePageState();
}

class _MyHomePageState extends State<MyHomePage> {
  String _result = 'Press the buttons to calculate';

  void _calculateAdd() {
    setState(() {
      try {
        final res = Calculator.add(10, 5);
        _result = '10 + 5 = $res';
      } catch (e) {
        _result = 'Error: $e';
      }
    });
  }

  void _calculateDivide() {
    setState(() {
      try {
        final res = Calculator.divide(20, 4);
        _result = '20 / 4 = $res';
      } on UniffiException catch (e) {
        _result = 'Error: $e';
      }
    });
  }

  void _calculateError() {
    setState(() {
      try {
        Calculator.divide(10, 0);
      } on UniffiException catch (e) {
        _result = 'Caught Expected Error: $e';
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        title: const Text('uniffi-go Calculator'),
      ),
      body: Center(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: <Widget>[
            const Icon(Icons.calculate, size: 64, color: Colors.deepPurple),
            const SizedBox(height: 20),
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: Colors.grey[200],
                borderRadius: BorderRadius.circular(12),
              ),
              child: Text(
                _result,
                style: Theme.of(context).textTheme.bodyLarge,
                textAlign: TextAlign.center,
              ),
            ),
            const SizedBox(height: 30),
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                ElevatedButton.icon(
                  onPressed: _calculateAdd,
                  icon: const Icon(Icons.add),
                  label: const Text('10 + 5'),
                ),
                const SizedBox(width: 10),
                ElevatedButton.icon(
                  onPressed: _calculateDivide,
                  icon: const Icon(Icons.horizontal_rule),
                  label: const Text('20 / 4'),
                ),
              ],
            ),
            const SizedBox(height: 15),
            TextButton.icon(
              onPressed: _calculateError,
              icon: const Icon(Icons.warning, color: Colors.orange),
              label: const Text('Try Divide by Zero'),
            ),
          ],
        ),
      ),
    );
  }
}

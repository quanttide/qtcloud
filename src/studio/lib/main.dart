import 'package:flutter/material.dart';

import 'open_url.dart';
import 'theme.dart';

void main() {
  runApp(const QtCloudApp());
}

/// 工作台入口：各云的管理后台。与 Lite 分工——Lite 管自己的手机端小事，
/// 工作台放需要坐在电脑前做的管理操作。
class Entry {
  const Entry({
    required this.name,
    required this.description,
    required this.url,
  });

  final String name;
  final String description;
  final String url;
}

const entries = <Entry>[
  Entry(
    name: '身份云 · 管理后台',
    description: '账号管理：登录后列出系统里的全部账号，含昵称、手机号、邮箱与角色',
    url: 'https://studio.auth.cloud.quanttide.com/',
  ),
];

class QtCloudApp extends StatelessWidget {
  const QtCloudApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮云工作台',
      theme: AppTheme.lightTheme,
      home: const _EntryList(),
    );
  }
}

class _EntryList extends StatelessWidget {
  const _EntryList();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('量潮云工作台')),
      body: ListView(
        padding: const EdgeInsets.symmetric(vertical: 8),
        children: [
          for (final entry in entries)
            Card(
              child: ListTile(
                title: Text(entry.name),
                subtitle: Padding(
                  padding: const EdgeInsets.only(top: 4),
                  child: Text('${entry.description}\n${entry.url}'),
                ),
                isThreeLine: true,
                trailing: const Icon(Icons.open_in_new, size: 18),
                onTap: () => openUrl(entry.url),
              ),
            ),
        ],
      ),
    );
  }
}

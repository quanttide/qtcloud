import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/tenant.dart';
import '../widgets/state_views.dart';

/// 根路径分流：单 Tenant 直入总览，多 Tenant 或无 Tenant 进工作空间列表。
class StartupGatePage extends StatefulWidget {
  const StartupGatePage({super.key, required this.workspaceRepository});

  final WorkspaceRepository workspaceRepository;

  @override
  State<StartupGatePage> createState() => _StartupGatePageState();
}

class _StartupGatePageState extends State<StartupGatePage> {
  late Future<List<Tenant>> _future;
  bool _navigated = false;

  @override
  void initState() {
    super.initState();
    _future = widget.workspaceRepository.listTenants();
  }

  void _retry() {
    setState(() {
      _navigated = false;
      _future = widget.workspaceRepository.listTenants();
    });
  }

  void _scheduleRedirect(List<Tenant> tenants) {
    if (_navigated) {
      return;
    }
    _navigated = true;
    final target = tenants.length == 1
        ? AppRoutes.overview(tenants.first.id)
        : AppRoutes.workspaces;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) {
        return;
      }
      context.go(target);
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: FutureBuilder<List<Tenant>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.hasError) {
              return AppErrorView(
                title: '加载工作空间失败',
                message: repositoryErrorMessage(snapshot.error),
                onRetry: _retry,
              );
            }
            if (snapshot.connectionState != ConnectionState.done) {
              return const AppLoadingView(message: '正在加载工作空间…');
            }
            final tenants = snapshot.data ?? const <Tenant>[];
            _scheduleRedirect(tenants);
            return AppLoadingView(
              message: tenants.length == 1 ? '正在进入工作空间…' : '正在打开工作空间列表…',
            );
          },
        ),
      ),
    );
  }
}

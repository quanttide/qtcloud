import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/organization_repository.dart';
import '../data/repository_exception.dart';
import '../models/organization.dart';
import '../widgets/state_views.dart';

/// 根路径分流：单组织直入概览，多组织或无组织进组织列表。
class StartupGatePage extends StatefulWidget {
  const StartupGatePage({super.key, required this.organizationRepository});

  final OrganizationRepository organizationRepository;

  @override
  State<StartupGatePage> createState() => _StartupGatePageState();
}

class _StartupGatePageState extends State<StartupGatePage> {
  late Future<List<Organization>> _future;
  bool _navigated = false;

  @override
  void initState() {
    super.initState();
    _future = widget.organizationRepository.listOrganizations();
  }

  void _retry() {
    setState(() {
      _navigated = false;
      _future = widget.organizationRepository.listOrganizations();
    });
  }

  void _scheduleRedirect(List<Organization> organizations) {
    if (_navigated) {
      return;
    }
    _navigated = true;
    final target = organizations.length == 1
        ? AppRoutes.overview(organizations.first.id)
        : AppRoutes.organizations;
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
        child: FutureBuilder<List<Organization>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.hasError) {
              return AppErrorView(
                title: '加载组织失败',
                message: repositoryErrorMessage(snapshot.error),
                onRetry: _retry,
              );
            }
            if (snapshot.connectionState != ConnectionState.done) {
              return const AppLoadingView(message: '正在加载组织…');
            }
            final organizations = snapshot.data ?? const <Organization>[];
            _scheduleRedirect(organizations);
            return AppLoadingView(
              message: organizations.length == 1 ? '正在进入组织…' : '正在打开组织列表…',
            );
          },
        ),
      ),
    );
  }
}

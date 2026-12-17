import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/app/app.dart';
import 'package:qtcloud_studio/data/product_repository.dart';
import 'package:qtcloud_studio/data/repository_exception.dart';
import 'package:qtcloud_studio/data/workspace_repository.dart';
import 'package:qtcloud_studio/models/organization.dart';
import 'package:qtcloud_studio/models/tenant.dart';
import 'package:qtcloud_studio/widgets/app_sidebar.dart';

const _singleTenant = Tenant(
  id: 'demo',
  title: '演示空间',
  organization: Organization(id: 'demo-org', name: '演示组织'),
  role: 'owner',
  productIds: ['auth'],
);

class _FlakyWorkspaceRepository extends WorkspaceRepository {
  _FlakyWorkspaceRepository();

  int calls = 0;

  @override
  Future<List<Tenant>> listTenants() async {
    calls++;
    if (calls == 1) {
      throw const RepositoryException('模拟故障');
    }
    return const [_singleTenant];
  }

  @override
  Future<Tenant?> findTenant(String tenantId) async {
    return tenantId == _singleTenant.id ? _singleTenant : null;
  }

  @override
  Future<List<TenantMember>> listMembers(String tenantId) async {
    return const [
      TenantMember(
        id: 'owner',
        name: '负责人',
        email: 'owner@example.com',
        role: 'owner',
      ),
    ];
  }
}

class _ControlledWorkspaceRepository extends WorkspaceRepository {
  final Completer<List<Tenant>> completer = Completer<List<Tenant>>();

  @override
  Future<List<Tenant>> listTenants() => completer.future;

  @override
  Future<Tenant?> findTenant(String tenantId) async {
    return tenantId == _singleTenant.id ? _singleTenant : null;
  }

  @override
  Future<List<TenantMember>> listMembers(String tenantId) async => const [];
}

Future<List<String>> _pumpApp(
  WidgetTester tester, {
  WorkspaceRepository? workspaceRepository,
  ProductRepository? productRepository,
}) async {
  final opened = <String>[];
  await tester.pumpWidget(
    QtCloudApp(
      workspaceRepository: workspaceRepository ?? MockWorkspaceRepository(),
      productRepository: productRepository ?? MockProductRepository(),
      urlOpener: opened.add,
    ),
  );
  await tester.pumpAndSettle();
  return opened;
}

Future<void> _enterFirstWorkspace(WidgetTester tester) async {
  await tester.tap(find.widgetWithText(OutlinedButton, '进入工作空间').first);
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('多 Tenant 进入工作空间选择页并按组织分组', (tester) async {
    await _pumpApp(tester);

    expect(find.text('选择工作空间'), findsOneWidget);
    expect(find.text('选择你要管理的工作空间。'), findsOneWidget);
    expect(find.text('创始团队'), findsOneWidget);
    expect(find.text('内部研发'), findsOneWidget);
    expect(find.text('示例组织'), findsOneWidget);
    expect(find.text('example-org'), findsOneWidget);
    expect(find.textContaining('演示数据'), findsOneWidget);
    expect(find.widgetWithText(OutlinedButton, '进入工作空间'), findsNWidgets(2));
  });

  testWidgets('单 Tenant 从根路径自动进入总览页', (tester) async {
    final repository = MockWorkspaceRepository(
      tenants: const [_singleTenant],
      members: const {
        'demo': [
          TenantMember(
            id: 'u1',
            name: '负责人',
            email: 'owner@example.com',
            role: 'owner',
          ),
        ],
      },
    );
    await _pumpApp(tester, workspaceRepository: repository);

    expect(find.text('选择工作空间'), findsNothing);
    expect(find.text('工作空间总览'), findsOneWidget);
    expect(find.text('演示空间 (demo)'), findsOneWidget);
  });

  testWidgets('无 Tenant 展示空状态并可重新加载', (tester) async {
    final repository = MockWorkspaceRepository(tenants: const []);
    await _pumpApp(tester, workspaceRepository: repository);

    expect(find.text('没有可访问的工作空间'), findsOneWidget);
    expect(find.textContaining('请联系组织管理员开通'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, '重新加载'), findsOneWidget);
  });

  testWidgets('加载中展示加载提示', (tester) async {
    final repository = _ControlledWorkspaceRepository();
    await tester.pumpWidget(QtCloudApp(workspaceRepository: repository));
    await tester.pump();

    expect(find.text('正在加载工作空间…'), findsOneWidget);

    repository.completer.complete(const [_singleTenant]);
    await tester.pumpAndSettle();
    expect(find.text('工作空间总览'), findsOneWidget);
  });

  testWidgets('加载失败展示错误并可重试', (tester) async {
    final repository = _FlakyWorkspaceRepository();
    await _pumpApp(tester, workspaceRepository: repository);

    expect(find.text('加载工作空间失败'), findsOneWidget);
    expect(find.text('模拟故障'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, '重试'));
    await tester.pumpAndSettle();

    expect(repository.calls, greaterThanOrEqualTo(2));
    expect(find.text('工作空间总览'), findsOneWidget);
  });

  testWidgets('总览页展示工作空间信息、管理系统、成员与最近访问', (tester) async {
    final opened = await _pumpApp(tester);
    await _enterFirstWorkspace(tester);

    expect(find.text('工作空间总览'), findsOneWidget);
    expect(find.text('管理当前工作空间中的业务系统与成员。'), findsOneWidget);
    expect(find.text('示例组织 / 创始团队'), findsOneWidget);
    expect(find.text('工作空间信息'), findsOneWidget);
    expect(find.text('创始团队 (example-tenant)'), findsOneWidget);
    expect(find.text('我的角色'), findsOneWidget);
    expect(find.text('所有者'), findsOneWidget);

    expect(find.text('身份云 · 管理后台'), findsOneWidget);
    expect(find.text('可访问'), findsOneWidget);
    expect(find.text('课程云 · 管理后台'), findsOneWidget);
    expect(find.text('规划中'), findsOneWidget);
    expect(find.text('管理后台规划中，暂未开通'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, '进入系统'), findsOneWidget);

    expect(find.text('12'), findsOneWidget);
    expect(find.text('2'), findsOneWidget);
    expect(find.text('10'), findsOneWidget);
    expect(find.text('还没有访问记录。打开某个管理系统后会显示在这里。'), findsOneWidget);

    final enterButton = find.widgetWithText(FilledButton, '进入系统');
    await tester.ensureVisible(enterButton);
    await tester.pumpAndSettle();
    await tester.tap(enterButton);
    await tester.pumpAndSettle();

    expect(opened, ['https://studio.auth.cloud.quanttide.com/']);
    expect(find.text('已在新标签页打开 身份云 · 管理后台'), findsOneWidget);
    expect(find.textContaining('上次打开'), findsOneWidget);
    expect(find.text('再次打开'), findsOneWidget);
  });

  testWidgets('顶栏切换工作空间重置到新总览并刷新租户产品', (tester) async {
    await _pumpApp(tester);
    await _enterFirstWorkspace(tester);

    expect(find.text('课程云 · 管理后台'), findsOneWidget);

    await tester.tap(find.byTooltip('切换工作空间'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('内部研发').last);
    await tester.pumpAndSettle();

    expect(find.text('内部研发 (example-internal)'), findsOneWidget);
    expect(find.text('工作空间总览'), findsOneWidget);
    expect(find.text('课程云 · 管理后台'), findsNothing);
    expect(find.text('身份云 · 管理后台'), findsOneWidget);
    expect(find.text('5'), findsOneWidget);
    expect(find.text('3'), findsOneWidget);
  });

  testWidgets('侧边栏可进入管理系统、成员管理与工作空间设置', (tester) async {
    await _pumpApp(tester);
    await _enterFirstWorkspace(tester);

    final sidebar = find.byType(AppSidebar);
    await tester.tap(find.descendant(of: sidebar, matching: find.text('管理系统')));
    await tester.pumpAndSettle();

    expect(find.text('创始团队 当前可用的管理系统。'), findsOneWidget);
    expect(
      find.text('产品目录来自平台清单，租户可用范围由 Provider 授权投影确定；前端不自行推断。'),
      findsOneWidget,
    );
    expect(find.text('身份云 · 管理后台'), findsOneWidget);

    await tester.tap(find.descendant(of: sidebar, matching: find.text('成员管理')));
    await tester.pumpAndSettle();

    expect(
      find.text('只读展示：Provider 成员接口接入后在此切换为真实数据，本版不提供成员变更操作。'),
      findsOneWidget,
    );
    expect(find.text('共 12 名成员 · 2 名管理员'), findsOneWidget);
    expect(find.text('负责人'), findsOneWidget);
    expect(find.text('成员 01'), findsOneWidget);
    expect(find.text('邀请成员'), findsNothing);

    await tester.tap(
      find.descendant(of: sidebar, matching: find.text('工作空间设置')),
    );
    await tester.pumpAndSettle();

    expect(find.text('基本信息'), findsOneWidget);
    expect(
      find.text('只读展示：工作空间设置的写入能力待 Provider 接口就绪后接入，本版不提供修改操作。'),
      findsOneWidget,
    );
    expect(find.textContaining('不作为授权凭据'), findsOneWidget);

    final manageButton = find.widgetWithText(OutlinedButton, '查看管理系统');
    await tester.ensureVisible(manageButton);
    await tester.pumpAndSettle();
    await tester.tap(manageButton);
    await tester.pumpAndSettle();
    expect(find.text('创始团队 当前可用的管理系统。'), findsOneWidget);
  });

  testWidgets('个人菜单跳转身份云 Lite 并诚实标注登录态未接入', (tester) async {
    final opened = await _pumpApp(tester);

    await tester.tap(find.byTooltip('个人菜单'));
    await tester.pumpAndSettle();
    expect(find.text('登录态待接入（演示模式）'), findsOneWidget);

    await tester.tap(find.text('个人账号'));
    await tester.pumpAndSettle();

    expect(opened, ['https://lite.auth.cloud.quanttide.com/']);
    expect(find.text('已在新标签页打开身份云 Lite 查看个人账号'), findsOneWidget);
  });

  testWidgets('窄屏隐藏侧边栏并可从抽屉导航', (tester) async {
    tester.view.physicalSize = const Size(600, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await _pumpApp(tester);
    expect(find.byType(AppSidebar), findsNothing);

    await _enterFirstWorkspace(tester);
    expect(find.byType(AppSidebar), findsNothing);
    expect(find.byTooltip('打开导航'), findsOneWidget);

    await tester.tap(find.byTooltip('打开导航'));
    await tester.pumpAndSettle();
    expect(find.byType(AppSidebar), findsOneWidget);

    await tester.tap(
      find.descendant(of: find.byType(AppSidebar), matching: find.text('成员管理')),
    );
    await tester.pumpAndSettle();
    expect(find.text('共 12 名成员 · 2 名管理员'), findsOneWidget);
  });
}

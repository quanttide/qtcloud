import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/app/app.dart';
import 'package:qtcloud_studio/app/auth_controller.dart';
import 'package:qtcloud_studio/data/auth_repository.dart';
import 'package:qtcloud_studio/data/product_repository.dart';
import 'package:qtcloud_studio/data/project_repository.dart';
import 'package:qtcloud_studio/data/repository_exception.dart';
import 'package:qtcloud_studio/data/organization_repository.dart';
import 'package:qtcloud_studio/data/session_store.dart';
import 'package:qtcloud_studio/models/organization.dart';
import 'package:qtcloud_studio/widgets/app_sidebar.dart';

import 'fakes.dart';

const _singleOrganization = Organization(
  id: 'demo',
  name: '演示组织',
  role: 'owner',
);

class _FlakyOrganizationRepository extends OrganizationRepository {
  int calls = 0;

  @override
  Future<List<Organization>> listOrganizations() async {
    calls++;
    if (calls == 1) {
      throw const RepositoryException('模拟故障');
    }
    return const [_singleOrganization];
  }

  @override
  Future<Organization?> findOrganization(String organizationId) async {
    return organizationId == _singleOrganization.id
        ? _singleOrganization
        : null;
  }
}

class _ThrowingOrganizationRepository extends OrganizationRepository {
  _ThrowingOrganizationRepository(this.error);

  final Object error;

  @override
  Future<List<Organization>> listOrganizations() async {
    throw error;
  }

  @override
  Future<Organization?> findOrganization(String organizationId) async {
    throw error;
  }
}

class _FakeAuthRepository implements AuthRepository {
  _FakeAuthRepository({this.error});

  final AuthException? error;
  String? lastUsername;
  String? lastPassword;

  @override
  Future<String> login({
    required String username,
    required String password,
  }) async {
    lastUsername = username;
    lastPassword = password;
    if (error != null) {
      throw error!;
    }
    return 'login-token';
  }
}

AuthController _authenticatedController() =>
    AuthController(store: MemorySessionStore('test-token'));

class _ControlledOrganizationRepository extends OrganizationRepository {
  final Completer<List<Organization>> completer =
      Completer<List<Organization>>();

  @override
  Future<List<Organization>> listOrganizations() => completer.future;

  @override
  Future<Organization?> findOrganization(String organizationId) async {
    return organizationId == _singleOrganization.id
        ? _singleOrganization
        : null;
  }
}

Future<List<String>> _pumpApp(
  WidgetTester tester, {
  OrganizationRepository? organizationRepository,
  ProjectRepository? projectRepository,
  ProductRepository? productRepository,
  AuthRepository? authRepository,
  AuthController? authController,
}) async {
  final opened = <String>[];
  await tester.pumpWidget(
    QtCloudApp(
      organizationRepository:
          organizationRepository ?? FakeOrganizationRepository(),
      projectRepository: projectRepository ?? FakeProjectRepository(),
      productRepository: productRepository ?? FakeProductRepository(),
      authRepository: authRepository ?? _FakeAuthRepository(),
      authController: authController ?? _authenticatedController(),
      urlOpener: opened.add,
    ),
  );
  await tester.pumpAndSettle();
  return opened;
}

Future<void> _enterFirstOrganization(WidgetTester tester) async {
  await tester.tap(find.widgetWithText(OutlinedButton, '进入组织').first);
  await tester.pumpAndSettle();
}

Future<void> _tapVisible(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Finder _sidebarText(String label) {
  return find.descendant(
    of: find.byType(AppSidebar),
    matching: find.text(label),
  );
}

void main() {
  testWidgets('未登录展示登录页，登录成功进入组织页', (tester) async {
    final authRepository = _FakeAuthRepository();
    await _pumpApp(
      tester,
      authRepository: authRepository,
      authController: AuthController(store: MemorySessionStore()),
    );

    expect(find.text('登录工作台'), findsOneWidget);
    await tester.enterText(
      find.byKey(const ValueKey('loginUsernameField')),
      ' alice ',
    );
    await tester.enterText(
      find.byKey(const ValueKey('loginPasswordField')),
      'secret',
    );
    await tester.tap(find.byKey(const ValueKey('loginSubmitButton')));
    await tester.pumpAndSettle();

    expect(authRepository.lastUsername, 'alice');
    expect(authRepository.lastPassword, 'secret');
    expect(find.text('选择组织'), findsOneWidget);
  });

  testWidgets('登录失败展示可读提示', (tester) async {
    await _pumpApp(
      tester,
      authRepository: _FakeAuthRepository(
        error: const AuthException('账号或密码不正确，或账号已停用。'),
      ),
      authController: AuthController(store: MemorySessionStore()),
    );

    await tester.enterText(
      find.byKey(const ValueKey('loginUsernameField')),
      'alice',
    );
    await tester.enterText(
      find.byKey(const ValueKey('loginPasswordField')),
      'wrong',
    );
    await tester.tap(find.byKey(const ValueKey('loginSubmitButton')));
    await tester.pumpAndSettle();

    expect(find.text('账号或密码不正确，或账号已停用。'), findsOneWidget);
  });

  testWidgets('多组织进入组织选择页', (tester) async {
    await _pumpApp(tester);

    expect(find.text('选择组织'), findsOneWidget);
    expect(find.text('选择你要管理的组织。'), findsOneWidget);
    expect(find.text('创始团队'), findsOneWidget);
    expect(find.text('内部研发'), findsOneWidget);
    expect(find.text('example-tenant'), findsOneWidget);
    expect(find.widgetWithText(OutlinedButton, '进入组织'), findsNWidgets(2));
  });

  testWidgets('单组织从根路径自动进入概览页', (tester) async {
    await _pumpApp(
      tester,
      organizationRepository: FakeOrganizationRepository(
        organizations: const [_singleOrganization],
      ),
    );

    expect(find.text('选择组织'), findsNothing);
    expect(find.text('当前组织的业务概览。'), findsOneWidget);
    expect(find.text('演示组织'), findsNWidgets(3));
    expect(find.text('当前组织'), findsNWidgets(2));
  });

  testWidgets('无组织展示空状态并可重新加载', (tester) async {
    await _pumpApp(
      tester,
      organizationRepository: FakeOrganizationRepository(
        organizations: const [],
      ),
    );

    expect(find.text('没有可访问的组织'), findsOneWidget);
    expect(find.textContaining('请联系管理员开通'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, '重新加载'), findsOneWidget);
  });

  testWidgets('加载中展示加载提示', (tester) async {
    final repository = _ControlledOrganizationRepository();
    await tester.pumpWidget(
      QtCloudApp(
        organizationRepository: repository,
        projectRepository: FakeProjectRepository(),
        productRepository: FakeProductRepository(),
        authRepository: _FakeAuthRepository(),
        authController: _authenticatedController(),
      ),
    );
    await tester.pump();

    expect(find.text('正在加载组织…'), findsOneWidget);

    repository.completer.complete(const [_singleOrganization]);
    await tester.pumpAndSettle();
    expect(find.text('当前组织的业务概览。'), findsOneWidget);
  });

  testWidgets('加载失败展示错误并可重试', (tester) async {
    final repository = _FlakyOrganizationRepository();
    await _pumpApp(tester, organizationRepository: repository);

    expect(find.text('加载组织失败'), findsOneWidget);
    expect(find.text('模拟故障'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, '重试'));
    await tester.pumpAndSettle();

    expect(repository.calls, greaterThanOrEqualTo(2));
    expect(find.text('当前组织的业务概览。'), findsOneWidget);
  });

  testWidgets('加载失败不展示底层异常文本', (tester) async {
    await _pumpApp(
      tester,
      organizationRepository: _ThrowingOrganizationRepository(
        StateError('GET /tenants 401 raw'),
      ),
    );

    expect(find.text('加载组织失败'), findsOneWidget);
    expect(find.textContaining('GET /tenants'), findsNothing);
    expect(find.textContaining('401'), findsNothing);
    expect(find.text('操作未能完成，请稍后重试。'), findsOneWidget);
  });

  testWidgets('概览页展示当前组织、项目与产品概览', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);

    expect(find.text('当前组织的业务概览。'), findsOneWidget);
    expect(find.text('当前组织'), findsNWidgets(2));
    expect(find.text('组织标识'), findsOneWidget);
    expect(find.text('example-tenant'), findsNWidgets(2));

    expect(find.text('项目看板'), findsNWidgets(2));
    expect(find.text('产品看板'), findsNWidgets(2));
    expect(find.text('身份云'), findsOneWidget);
    expect(find.text('身份云套件'), findsOneWidget);
    await tester.ensureVisible(find.text('最近活动'));
    expect(find.text('最近活动'), findsOneWidget);
    expect(find.text('操作记录待接入真实数据后展示。'), findsOneWidget);
  });

  testWidgets('侧边栏可进入项目、产品与设置页面', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);

    await tester.tap(_sidebarText('项目看板'));
    await tester.pumpAndSettle();
    expect(find.text('管理当前组织中的项目。'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, '新建项目'), findsOneWidget);
    expect(find.text('identity'), findsOneWidget);
    expect(find.text('course'), findsOneWidget);
    expect(find.text('recruitment'), findsOneWidget);

    await tester.tap(_sidebarText('产品看板'));
    await tester.pumpAndSettle();
    expect(find.text('当前组织可用的产品。'), findsOneWidget);
    expect(find.text('身份云套件'), findsOneWidget);
    expect(find.text('课程云套件'), findsOneWidget);

    await tester.tap(_sidebarText('设置'));
    await tester.pumpAndSettle();
    expect(find.text('当前组织的基本信息。'), findsOneWidget);
    expect(find.text('组织信息'), findsOneWidget);
    expect(find.text('创始团队'), findsNWidgets(3));
    expect(find.text('example-tenant'), findsNWidgets(2));
    expect(find.text('我的角色'), findsOneWidget);
    expect(find.textContaining('不作为授权凭据'), findsOneWidget);
  });

  testWidgets('新建项目进入详情页，返回列表可见新项目', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);
    await tester.tap(_sidebarText('项目看板'));
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FilledButton, '新建项目'));
    await tester.pumpAndSettle();
    expect(find.text('新建项目'), findsOneWidget);

    await tester.enterText(
      find.byKey(const ValueKey('projectNameField')),
      'new-project',
    );
    await tester.enterText(
      find.byKey(const ValueKey('projectTitleField')),
      '新项目',
    );
    await tester.enterText(
      find.byKey(const ValueKey('projectDescriptionField')),
      '项目说明',
    );
    await _tapVisible(
      tester,
      find.byKey(const ValueKey('projectSubmitButton')),
    );

    expect(find.text('已创建项目 新项目'), findsOneWidget);
    expect(find.text('新项目'), findsNWidgets(2));
    expect(find.text('new-project · 项目说明'), findsOneWidget);
    expect(find.text('概览'), findsNWidgets(3));

    await _tapVisible(tester, find.text('项目列表'));
    expect(find.text('管理当前组织中的项目。'), findsOneWidget);
    expect(find.text('new-project'), findsOneWidget);
  });

  testWidgets('项目详情展示分类与资源分页，可编辑并保存资源', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);
    await tester.tap(_sidebarText('项目看板'));
    await tester.pumpAndSettle();

    await _tapVisible(tester, find.text('identity'));
    expect(find.text('身份云'), findsNWidgets(2));
    expect(find.text('平台团队'), findsOneWidget);

    await tester.tap(find.text('分类'));
    await tester.pumpAndSettle();
    expect(find.text('项目启用的分类。分类下仍有资源时不能停用。'), findsOneWidget);
    expect(find.text('docs'), findsOneWidget);
    expect(find.text('文档'), findsOneWidget);
    expect(find.text('6'), findsOneWidget);
    expect(find.text('decisions'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, '启用分类'));
    await tester.pumpAndSettle();
    expect(find.text('启用分类'), findsNWidgets(2));
    await tester.tap(find.text('路线'));
    await tester.pumpAndSettle();
    expect(find.text('已启用分类 路线'), findsOneWidget);
    expect(find.text('roadmap'), findsOneWidget);
    await tester.pump(const Duration(seconds: 5));
    await tester.pumpAndSettle();

    await tester.tap(find.text('资源'));
    await tester.pumpAndSettle();
    expect(find.text('api-reference.md'), findsOneWidget);
    expect(find.text('getting-started.md'), findsOneWidget);
    expect(find.text('第 1 页'), findsOneWidget);
    expect(find.text('sso.md'), findsNothing);

    await _tapVisible(tester, find.widgetWithText(OutlinedButton, '下一页'));
    expect(find.text('第 2 页'), findsOneWidget);
    expect(find.text('sso.md'), findsOneWidget);
    expect(find.text('getting-started.md'), findsNothing);

    await _tapVisible(tester, find.widgetWithText(OutlinedButton, '上一页'));
    expect(find.text('第 1 页'), findsOneWidget);
    expect(find.text('getting-started.md'), findsOneWidget);

    await _tapVisible(tester, find.text('getting-started.md'));
    expect(find.text('编辑资源'), findsOneWidget);
    final contentField = find.byKey(const ValueKey('resourceContentField'));
    final field = tester.widget<TextField>(contentField);
    expect(field.controller?.text, contains('欢迎使用身份云'));

    await tester.enterText(contentField, '# 更新后的内容\n');
    await _tapVisible(tester, find.byKey(const ValueKey('resourceSaveButton')));
    expect(find.text('已保存资源 getting-started.md'), findsOneWidget);
  });

  testWidgets('新建资源保存后回到资源列表', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);
    await tester.tap(_sidebarText('项目看板'));
    await tester.pumpAndSettle();
    await _tapVisible(tester, find.text('identity'));
    await tester.tap(find.text('资源'));
    await tester.pumpAndSettle();

    await _tapVisible(tester, find.widgetWithText(FilledButton, '新建资源'));
    expect(find.text('新建资源'), findsOneWidget);
    await tester.enterText(
      find.byKey(const ValueKey('resourceNameField')),
      'new-guide.md',
    );
    await tester.enterText(
      find.byKey(const ValueKey('resourceContentField')),
      '# 新指南\n',
    );
    await _tapVisible(tester, find.byKey(const ValueKey('resourceSaveButton')));

    expect(find.text('已保存资源 new-guide.md'), findsOneWidget);
    expect(find.text('第 1 页'), findsOneWidget);
    expect(find.text('new-guide.md'), findsOneWidget);
  });

  testWidgets('产品看板点击产品进入详情页', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);
    await tester.tap(_sidebarText('产品看板'));
    await tester.pumpAndSettle();

    await _tapVisible(tester, find.text('身份云套件'));
    expect(find.text('身份云套件'), findsNWidgets(2));
    expect(find.text('面向企业客户的账号、角色与认证服务'), findsOneWidget);
    expect(find.text('可访问'), findsOneWidget);
    expect(
      find.text('https://studio.auth.cloud.quanttide.com/'),
      findsOneWidget,
    );
    expect(
      find.text('产品数据来自 Provider 产品入口清单（surface=studio）。'),
      findsOneWidget,
    );
  });

  testWidgets('顶栏切换组织重置到新概览并刷新业务对象', (tester) async {
    await _pumpApp(tester);
    await _enterFirstOrganization(tester);

    expect(find.text('身份云'), findsOneWidget);
    expect(find.text('身份云套件'), findsOneWidget);

    await tester.tap(find.byTooltip('切换组织'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('内部研发').last);
    await tester.pumpAndSettle();

    expect(find.text('当前组织的业务概览。'), findsOneWidget);
    expect(find.text('内部工具'), findsNWidgets(2));
    expect(find.text('身份云'), findsNothing);
    expect(find.text('身份云套件'), findsNothing);
  });

  testWidgets('个人菜单跳转身份云 Lite 并可退出登录', (tester) async {
    final authController = _authenticatedController();
    final opened = await _pumpApp(tester, authController: authController);

    await tester.tap(find.byTooltip('个人菜单'));
    await tester.pumpAndSettle();
    expect(find.text('退出登录'), findsOneWidget);

    await tester.tap(find.text('个人账号'));
    await tester.pumpAndSettle();

    expect(opened, ['https://lite.auth.cloud.quanttide.com/']);
    expect(find.text('已在新标签页打开身份云 Lite 查看个人账号'), findsOneWidget);

    await tester.tap(find.byTooltip('个人菜单'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('退出登录'));
    await tester.pumpAndSettle();

    expect(authController.isAuthenticated, isFalse);
    expect(find.text('登录工作台'), findsOneWidget);
  });

  testWidgets('窄屏隐藏侧边栏并可从抽屉导航', (tester) async {
    tester.view.physicalSize = const Size(600, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await _pumpApp(tester);
    expect(find.byType(AppSidebar), findsNothing);

    await _enterFirstOrganization(tester);
    expect(find.byType(AppSidebar), findsNothing);
    expect(find.byTooltip('打开导航'), findsOneWidget);

    await tester.tap(find.byTooltip('打开导航'));
    await tester.pumpAndSettle();
    expect(find.byType(AppSidebar), findsOneWidget);

    await tester.tap(_sidebarText('项目看板'));
    await tester.pumpAndSettle();
    expect(find.text('管理当前组织中的项目。'), findsOneWidget);
  });
}

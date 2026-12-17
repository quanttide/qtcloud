import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../models/category.dart';
import '../models/project.dart';
import '../models/resource.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';
import '../widgets/project_page_shell.dart';
import '../widgets/state_views.dart';
import '../widgets/table_card.dart';

class ProjectResourcesPage extends StatelessWidget {
  const ProjectResourcesPage({
    super.key,
    required this.organizationId,
    required this.projectName,
    required this.projectRepository,
    this.initialCategory,
  });

  final String organizationId;
  final String projectName;
  final ProjectRepository projectRepository;
  final String? initialCategory;

  @override
  Widget build(BuildContext context) {
    return ProjectPageShell(
      organizationId: organizationId,
      projectName: projectName,
      activeTab: ProjectTab.resources,
      projectRepository: projectRepository,
      builder: (context, project) => _ResourcesContent(
        organizationId: organizationId,
        projectName: projectName,
        project: project,
        projectRepository: projectRepository,
        initialCategory: initialCategory,
      ),
    );
  }
}

class _ResourcesContent extends StatefulWidget {
  const _ResourcesContent({
    required this.organizationId,
    required this.projectName,
    required this.project,
    required this.projectRepository,
    this.initialCategory,
  });

  final String organizationId;
  final String projectName;
  final Project project;
  final ProjectRepository projectRepository;
  final String? initialCategory;

  @override
  State<_ResourcesContent> createState() => _ResourcesContentState();
}

class _ResourcesContentState extends State<_ResourcesContent> {
  List<Category> _categories = const [];
  Category? _selectedCategory;
  ResourcePage? _page;
  String? _currentCursor;
  final List<String?> _previousCursors = <String?>[];
  bool _loadingCategories = true;
  bool _loadingResources = false;
  String? _error;

  int get _pageNumber => _previousCursors.length + 1;

  @override
  void initState() {
    super.initState();
    _init();
  }

  @override
  void didUpdateWidget(covariant _ResourcesContent oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.projectName != widget.projectName ||
        oldWidget.projectRepository != widget.projectRepository ||
        oldWidget.initialCategory != widget.initialCategory) {
      _init();
    }
  }

  Future<void> _init() async {
    setState(() {
      _loadingCategories = true;
      _error = null;
    });
    try {
      final categories = await widget.projectRepository.listCategories(
        widget.organizationId,
        widget.projectName,
      );
      if (!mounted) {
        return;
      }
      Category? selected;
      for (final category in categories) {
        if (category.name == widget.initialCategory) {
          selected = category;
          break;
        }
      }
      selected ??= categories.isEmpty ? null : categories.first;
      setState(() {
        _categories = categories;
        _selectedCategory = selected;
        _loadingCategories = false;
      });
      if (selected != null) {
        await _loadResources(reset: true);
      }
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _loadingCategories = false;
        _error = repositoryErrorMessage(error);
      });
    }
  }

  Future<void> _loadResources({required bool reset}) async {
    final category = _selectedCategory;
    if (category == null) {
      return;
    }
    if (reset) {
      _previousCursors.clear();
      _currentCursor = null;
    }
    setState(() {
      _loadingResources = true;
      _error = null;
    });
    try {
      final page = await widget.projectRepository.listResources(
        widget.organizationId,
        widget.projectName,
        category.name,
        cursor: _currentCursor,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _page = page;
        _loadingResources = false;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _loadingResources = false;
        _error = repositoryErrorMessage(error);
      });
    }
  }

  void _selectCategory(String? categoryName) {
    if (categoryName == null || categoryName == _selectedCategory?.name) {
      return;
    }
    context.go(
      AppRoutes.projectResources(
        widget.organizationId,
        widget.projectName,
        category: categoryName,
      ),
    );
  }

  Future<void> _nextPage() async {
    final page = _page;
    if (page == null || !page.hasNext) {
      return;
    }
    _previousCursors.add(_currentCursor);
    _currentCursor = page.nextCursor;
    await _loadResources(reset: false);
  }

  Future<void> _previousPage() async {
    if (_previousCursors.isEmpty) {
      return;
    }
    _currentCursor = _previousCursors.removeLast();
    await _loadResources(reset: false);
  }

  @override
  Widget build(BuildContext context) {
    if (_loadingCategories) {
      return const AppLoadingView(message: '正在加载分类…');
    }
    if (_error != null && _categories.isEmpty) {
      return AppErrorView(title: '加载资源失败', message: _error!, onRetry: _init);
    }
    if (_categories.isEmpty) {
      return Card(
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text(
                '项目还没有启用分类，请先到分类页面启用分类。',
                style: TextStyle(
                  fontSize: 14,
                  height: 1.5,
                  color: AppColors.textSecondary,
                ),
              ),
              const SizedBox(height: 12),
              OutlinedButton(
                onPressed: () => context.go(
                  AppRoutes.projectCategories(
                    widget.organizationId,
                    widget.projectName,
                  ),
                ),
                child: const Text('前往分类'),
              ),
            ],
          ),
        ),
      );
    }
    final selected = _selectedCategory!;
    final page = _page;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            const Text(
              '分类',
              style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
            ),
            const SizedBox(width: 8),
            DropdownButton<String>(
              value: selected.name,
              onChanged: _selectCategory,
              items: [
                for (final category in _categories)
                  DropdownMenuItem<String>(
                    value: category.name,
                    child: Text(
                      '${category.title} (${category.name})',
                      style: const TextStyle(
                        fontSize: 14,
                        color: AppColors.textBody,
                      ),
                    ),
                  ),
              ],
            ),
            const Spacer(),
            FilledButton.icon(
              onPressed: () => context.go(
                AppRoutes.resourceNew(
                  widget.organizationId,
                  widget.projectName,
                  category: selected.name,
                ),
              ),
              icon: const Icon(Icons.add, size: 18),
              label: const Text('新建资源'),
            ),
          ],
        ),
        const SizedBox(height: 16),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: Text(
              _error!,
              style: const TextStyle(fontSize: 14, color: AppColors.warning),
            ),
          ),
        if (_loadingResources && page == null)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 40),
            child: AppLoadingView(message: '正在加载资源…'),
          )
        else
          TableCard(
            emptyMessage: '当前分类下还没有资源。点击“新建资源”创建。',
            columns: const [
              TableColumnSpec('名称', flex: 3),
              TableColumnSpec('大小', flex: 1),
              TableColumnSpec('更新时间', flex: 2),
            ],
            rows: [
              for (final resource in page?.resources ?? const <Resource>[])
                TableRowData(
                  onTap: () => context.go(
                    AppRoutes.resourceEdit(
                      widget.organizationId,
                      widget.projectName,
                      selected.name,
                      resource.name,
                    ),
                  ),
                  cells: [
                    Text(
                      resource.name,
                      style: const TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: AppColors.textPrimary,
                      ),
                    ),
                    Text(
                      formatFileSize(resource.size),
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppColors.textSecondary,
                      ),
                    ),
                    Text(
                      formatDateTime(resource.updatedAt),
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        const SizedBox(height: 16),
        Row(
          children: [
            OutlinedButton(
              onPressed: _previousCursors.isEmpty || _loadingResources
                  ? null
                  : _previousPage,
              child: const Text('上一页'),
            ),
            const SizedBox(width: 12),
            Text(
              '第 $_pageNumber 页',
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
            const SizedBox(width: 12),
            OutlinedButton(
              onPressed: page == null || !page.hasNext || _loadingResources
                  ? null
                  : _nextPage,
              child: const Text('下一页'),
            ),
          ],
        ),
      ],
    );
  }
}

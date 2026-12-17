import 'package:flutter/material.dart';

import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../models/category.dart';
import '../models/project.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';
import '../widgets/project_page_shell.dart';
import '../widgets/state_views.dart';
import '../widgets/table_card.dart';

class ProjectCategoriesPage extends StatelessWidget {
  const ProjectCategoriesPage({
    super.key,
    required this.organizationId,
    required this.projectName,
    required this.projectRepository,
  });

  final String organizationId;
  final String projectName;
  final ProjectRepository projectRepository;

  @override
  Widget build(BuildContext context) {
    return ProjectPageShell(
      organizationId: organizationId,
      projectName: projectName,
      activeTab: ProjectTab.categories,
      projectRepository: projectRepository,
      builder: (context, project) => _CategoriesContent(
        organizationId: organizationId,
        projectName: projectName,
        project: project,
        projectRepository: projectRepository,
      ),
    );
  }
}

class _CategoriesData {
  const _CategoriesData({required this.categories, required this.vocabulary});

  final List<Category> categories;
  final List<CategoryVocabulary> vocabulary;
}

class _CategoriesContent extends StatefulWidget {
  const _CategoriesContent({
    required this.organizationId,
    required this.projectName,
    required this.project,
    required this.projectRepository,
  });

  final String organizationId;
  final String projectName;
  final Project project;
  final ProjectRepository projectRepository;

  @override
  State<_CategoriesContent> createState() => _CategoriesContentState();
}

class _CategoriesContentState extends State<_CategoriesContent> {
  late Future<_CategoriesData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant _CategoriesContent oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.projectName != widget.projectName ||
        oldWidget.projectRepository != widget.projectRepository) {
      _future = _fetch();
    }
  }

  Future<_CategoriesData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.projectRepository.listCategories(
        widget.organizationId,
        widget.projectName,
      ),
      widget.projectRepository.listCategoryVocabulary(
        widget.organizationId,
        widget.projectName,
      ),
    ]);
    return _CategoriesData(
      categories: results[0] as List<Category>,
      vocabulary: results[1] as List<CategoryVocabulary>,
    );
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  Future<void> _enableCategory(_CategoriesData data) async {
    final enabled = data.categories.map((category) => category.name).toSet();
    final available = data.vocabulary
        .where((item) => !enabled.contains(item.name))
        .toList();
    final selected = await showDialog<CategoryVocabulary>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('启用分类'),
        content: SizedBox(
          width: 420,
          child: available.isEmpty
              ? const Text(
                  '结构清单中的分类都已启用。',
                  style: TextStyle(
                    fontSize: 14,
                    color: AppColors.textSecondary,
                  ),
                )
              : Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    for (final item in available)
                      ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(
                          item.title,
                          style: const TextStyle(fontSize: 14),
                        ),
                        subtitle: Text(
                          item.description == null
                              ? item.name
                              : '${item.name} · ${item.description}',
                          style: const TextStyle(fontSize: 12),
                        ),
                        onTap: () => Navigator.of(dialogContext).pop(item),
                      ),
                  ],
                ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(),
            child: const Text('取消'),
          ),
        ],
      ),
    );
    if (selected == null || !mounted) {
      return;
    }
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.projectRepository.enableCategory(
        widget.organizationId,
        widget.projectName,
        selected.name,
      );
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(
        SnackBar(content: Text('已启用分类 ${selected.title}')),
      );
      _reload();
    } catch (error) {
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(
        SnackBar(content: Text(repositoryErrorMessage(error))),
      );
    }
  }

  Future<void> _disableCategory(Category category) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.projectRepository.disableCategory(
        widget.organizationId,
        widget.projectName,
        category.name,
      );
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(
        SnackBar(content: Text('已停用分类 ${category.title}')),
      );
      _reload();
    } catch (error) {
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(
        SnackBar(content: Text(repositoryErrorMessage(error))),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_CategoriesData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载分类…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载分类失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return const AppLoadingView(message: '正在加载分类…');
        }
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                const Expanded(
                  child: Text(
                    '项目启用的分类。分类下仍有资源时不能停用。',
                    style: TextStyle(
                      fontSize: 14,
                      color: AppColors.textSecondary,
                    ),
                  ),
                ),
                FilledButton.tonalIcon(
                  onPressed: () => _enableCategory(data),
                  icon: const Icon(Icons.add, size: 18),
                  label: const Text('启用分类'),
                ),
              ],
            ),
            const SizedBox(height: 16),
            TableCard(
              emptyMessage: '项目还没有启用分类。点击“启用分类”从结构清单词表中选择。',
              columns: const [
                TableColumnSpec('名称', flex: 2),
                TableColumnSpec('标题', flex: 2),
                TableColumnSpec('资源数', flex: 1),
                TableColumnSpec('更新时间', flex: 2),
                TableColumnSpec('操作', flex: 1),
              ],
              rows: [
                for (final category in data.categories)
                  TableRowData(
                    cells: [
                      Text(
                        category.name,
                        style: const TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                          color: AppColors.textPrimary,
                        ),
                      ),
                      Text(
                        category.title,
                        style: const TextStyle(
                          fontSize: 14,
                          color: AppColors.textBody,
                        ),
                      ),
                      Text(
                        '${category.resourceCount}',
                        style: const TextStyle(
                          fontSize: 14,
                          color: AppColors.textBody,
                        ),
                      ),
                      Text(
                        formatDateTime(category.updatedAt),
                        style: const TextStyle(
                          fontSize: 12,
                          color: AppColors.textSecondary,
                        ),
                      ),
                      Align(
                        alignment: Alignment.centerLeft,
                        child: TextButton(
                          onPressed: category.resourceCount == 0
                              ? () => _disableCategory(category)
                              : null,
                          child: const Text('停用'),
                        ),
                      ),
                    ],
                  ),
              ],
            ),
          ],
        );
      },
    );
  }
}

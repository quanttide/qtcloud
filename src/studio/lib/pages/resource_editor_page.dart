import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';
import '../widgets/notice_banner.dart';
import '../widgets/project_page_shell.dart';
import '../widgets/state_views.dart';

class ResourceEditorPage extends StatelessWidget {
  const ResourceEditorPage({
    super.key,
    required this.organizationId,
    required this.projectName,
    required this.categoryName,
    required this.resourceName,
    required this.projectRepository,
  });

  final String organizationId;
  final String projectName;
  final String categoryName;
  final String? resourceName;
  final ProjectRepository projectRepository;

  @override
  Widget build(BuildContext context) {
    return ProjectPageShell(
      organizationId: organizationId,
      projectName: projectName,
      activeTab: ProjectTab.resources,
      projectRepository: projectRepository,
      builder: (context, project) => _ResourceEditorContent(
        organizationId: organizationId,
        projectName: projectName,
        categoryName: categoryName,
        resourceName: resourceName,
        projectRepository: projectRepository,
      ),
    );
  }
}

class _ResourceEditorContent extends StatefulWidget {
  const _ResourceEditorContent({
    required this.organizationId,
    required this.projectName,
    required this.categoryName,
    required this.resourceName,
    required this.projectRepository,
  });

  final String organizationId;
  final String projectName;
  final String categoryName;
  final String? resourceName;
  final ProjectRepository projectRepository;

  @override
  State<_ResourceEditorContent> createState() => _ResourceEditorContentState();
}

class _ResourceEditorContentState extends State<_ResourceEditorContent> {
  final TextEditingController _nameController = TextEditingController();
  final TextEditingController _contentController = TextEditingController();
  bool _loading = false;
  bool _saving = false;
  String? _error;
  String? _saveError;
  String? _etag;
  DateTime? _updatedAt;

  bool get _isNew => widget.resourceName == null;

  @override
  void initState() {
    super.initState();
    if (_isNew) {
      _loading = false;
    } else {
      _loadResource();
    }
  }

  @override
  void didUpdateWidget(covariant _ResourceEditorContent oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.resourceName != widget.resourceName ||
        oldWidget.categoryName != widget.categoryName ||
        oldWidget.organizationId != widget.organizationId ||
        oldWidget.projectName != widget.projectName ||
        oldWidget.projectRepository != widget.projectRepository) {
      if (_isNew) {
        _nameController.clear();
        _contentController.clear();
        _etag = null;
        _updatedAt = null;
        _error = null;
        _saveError = null;
        _loading = false;
      } else {
        _loadResource();
      }
    }
  }

  @override
  void dispose() {
    _nameController.dispose();
    _contentController.dispose();
    super.dispose();
  }

  Future<void> _loadResource() async {
    setState(() {
      _loading = true;
      _error = null;
      _saveError = null;
    });
    try {
      if (widget.categoryName.isEmpty) {
        throw const RepositoryException('缺少分类参数，无法打开资源。');
      }
      final resource = await widget.projectRepository.getResource(
        widget.organizationId,
        widget.projectName,
        widget.categoryName,
        widget.resourceName!,
      );
      if (!mounted) {
        return;
      }
      _contentController.text = resource.content ?? '';
      setState(() {
        _etag = resource.etag;
        _updatedAt = resource.updatedAt;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _loading = false;
        _error = repositoryErrorMessage(error);
      });
    }
  }

  Future<void> _save() async {
    final resourceName = _isNew
        ? _nameController.text.trim()
        : widget.resourceName!;
    if (_isNew && resourceName.isEmpty) {
      setState(() {
        _saveError = '请输入资源名称';
      });
      return;
    }
    if (resourceName.contains('/')) {
      setState(() {
        _saveError = '资源名称不能包含斜杠';
      });
      return;
    }
    setState(() {
      _saving = true;
      _saveError = null;
    });
    final messenger = ScaffoldMessenger.of(context);
    try {
      final saved = await widget.projectRepository.putResource(
        widget.organizationId,
        widget.projectName,
        widget.categoryName,
        resourceName,
        _contentController.text,
        ifMatch: _isNew ? null : _etag,
      );
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(SnackBar(content: Text('已保存资源 ${saved.name}')));
      if (_isNew) {
        context.go(
          AppRoutes.projectResources(
            widget.organizationId,
            widget.projectName,
            category: widget.categoryName,
          ),
        );
        return;
      }
      setState(() {
        _saving = false;
        _etag = saved.etag;
        _updatedAt = saved.updatedAt;
      });
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _saving = false;
        _saveError = repositoryErrorMessage(error);
      });
      messenger.showSnackBar(
        SnackBar(content: Text(repositoryErrorMessage(error))),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    if (widget.categoryName.isEmpty) {
      return const Card(
        child: Padding(
          padding: EdgeInsets.all(20),
          child: Text(
            '缺少分类参数，请从资源列表重新进入。',
            style: TextStyle(fontSize: 14, color: AppColors.textSecondary),
          ),
        ),
      );
    }
    if (_loading) {
      return const AppLoadingView(message: '正在加载资源…');
    }
    if (_error != null) {
      return AppErrorView(
        title: '加载资源失败',
        message: _error!,
        onRetry: _loadResource,
      );
    }
    final isConflict = _saveError != null && _saveError!.contains('修改');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          _isNew ? '新建资源' : '编辑资源',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: 4),
        Text(
          '分类 ${widget.categoryName}'
          '${_updatedAt == null ? '' : ' · 更新时间 ${formatDateTime(_updatedAt!)}'}',
          style: const TextStyle(fontSize: 12, color: AppColors.textSecondary),
        ),
        const SizedBox(height: 16),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (_isNew)
                  TextField(
                    key: const ValueKey('resourceNameField'),
                    controller: _nameController,
                    decoration: const InputDecoration(
                      labelText: '资源名称',
                      helperText: '例如 getting-started.md',
                      border: OutlineInputBorder(),
                    ),
                  )
                else
                  Padding(
                    padding: const EdgeInsets.only(bottom: 16),
                    child: Row(
                      children: [
                        const SizedBox(
                          width: 100,
                          child: Text(
                            '名称',
                            style: TextStyle(
                              fontSize: 12,
                              color: AppColors.textSecondary,
                            ),
                          ),
                        ),
                        Expanded(
                          child: Text(
                            widget.resourceName!,
                            style: const TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                              color: AppColors.textPrimary,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                if (_isNew) const SizedBox(height: 16),
                TextField(
                  key: const ValueKey('resourceContentField'),
                  controller: _contentController,
                  minLines: 12,
                  maxLines: null,
                  style: const TextStyle(
                    fontSize: 14,
                    height: 1.5,
                    fontFamily: 'monospace',
                    color: AppColors.textBody,
                  ),
                  decoration: const InputDecoration(
                    labelText: '内容（Markdown）',
                    alignLabelWithHint: true,
                    border: OutlineInputBorder(),
                  ),
                ),
                if (_saveError != null) ...[
                  const SizedBox(height: 12),
                  NoticeBanner(
                    message: _saveError!,
                    icon: Icons.warning_amber_outlined,
                    background: AppColors.warningBackground,
                    foreground: AppColors.warning,
                  ),
                  if (isConflict) ...[
                    const SizedBox(height: 8),
                    OutlinedButton(
                      onPressed: _loadResource,
                      child: const Text('重新加载资源'),
                    ),
                  ],
                ],
              ],
            ),
          ),
        ),
        const SizedBox(height: 20),
        Row(
          children: [
            OutlinedButton(
              onPressed: _saving
                  ? null
                  : () => context.go(
                      AppRoutes.projectResources(
                        widget.organizationId,
                        widget.projectName,
                        category: widget.categoryName,
                      ),
                    ),
              child: const Text('取消'),
            ),
            const Spacer(),
            FilledButton(
              key: const ValueKey('resourceSaveButton'),
              onPressed: _saving ? null : _save,
              child: _saving
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : Text(_isNew ? '创建资源' : '保存'),
            ),
          ],
        ),
      ],
    );
  }
}

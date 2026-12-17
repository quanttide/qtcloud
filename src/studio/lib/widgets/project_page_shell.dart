import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../models/project.dart';
import '../theme/app_theme.dart';

import '../widgets/page_container.dart';
import 'state_views.dart';

enum ProjectTab { overview, categories, resources }

class ProjectPageShell extends StatefulWidget {
  const ProjectPageShell({
    super.key,
    required this.organizationId,
    required this.projectName,
    required this.activeTab,
    required this.projectRepository,
    required this.builder,
  });

  final String organizationId;
  final String projectName;
  final ProjectTab activeTab;
  final ProjectRepository projectRepository;
  final Widget Function(BuildContext context, Project project) builder;

  @override
  State<ProjectPageShell> createState() => _ProjectPageShellState();
}

class _ProjectPageShellState extends State<ProjectPageShell> {
  late Future<Project?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.projectRepository.findProject(
      widget.organizationId,
      widget.projectName,
    );
  }

  @override
  void didUpdateWidget(covariant ProjectPageShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.projectName != widget.projectName ||
        oldWidget.projectRepository != widget.projectRepository) {
      _future = widget.projectRepository.findProject(
        widget.organizationId,
        widget.projectName,
      );
    }
  }

  void _reload() {
    setState(() {
      _future = widget.projectRepository.findProject(
        widget.organizationId,
        widget.projectName,
      );
    });
  }

  void _go(ProjectTab tab) {
    switch (tab) {
      case ProjectTab.overview:
        context.go(
          AppRoutes.project(widget.organizationId, widget.projectName),
        );
      case ProjectTab.categories:
        context.go(
          AppRoutes.projectCategories(
            widget.organizationId,
            widget.projectName,
          ),
        );
      case ProjectTab.resources:
        context.go(
          AppRoutes.projectResources(widget.organizationId, widget.projectName),
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<Project?>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载项目…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载项目失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final project = snapshot.data;
        if (project == null) {
          return AppEmptyView(
            icon: Icons.folder_off_outlined,
            title: '项目不存在',
            message: '未找到项目 ${widget.projectName}，请返回项目列表重新进入。',
            actionLabel: '返回项目列表',
            onAction: () =>
                context.go(AppRoutes.projects(widget.organizationId)),
          );
        }
        return PageContainer(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextButton.icon(
                onPressed: () =>
                    context.go(AppRoutes.projects(widget.organizationId)),
                icon: const Icon(Icons.arrow_back, size: 16),
                label: const Text('项目列表'),
                style: TextButton.styleFrom(
                  padding: EdgeInsets.zero,
                  minimumSize: const Size(0, 32),
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                project.title,
                style: Theme.of(context).textTheme.displaySmall,
              ),
              const SizedBox(height: 4),
              Text(
                '${project.name} · ${project.description.isEmpty ? '暂无说明' : project.description}',
                style: const TextStyle(
                  fontSize: 16,
                  height: 1.5,
                  color: AppColors.textSecondary,
                ),
              ),
              const SizedBox(height: 20),
              _ProjectTabs(activeTab: widget.activeTab, onSelect: _go),
              const SizedBox(height: 20),
              widget.builder(context, project),
            ],
          ),
        );
      },
    );
  }
}

class _ProjectTabs extends StatelessWidget {
  const _ProjectTabs({required this.activeTab, required this.onSelect});

  final ProjectTab activeTab;
  final ValueChanged<ProjectTab> onSelect;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: AppColors.border)),
      ),
      child: Row(
        children: [
          _TabButton(
            label: '概览',
            selected: activeTab == ProjectTab.overview,
            onTap: () => onSelect(ProjectTab.overview),
          ),
          _TabButton(
            label: '分类',
            selected: activeTab == ProjectTab.categories,
            onTap: () => onSelect(ProjectTab.categories),
          ),
          _TabButton(
            label: '资源',
            selected: activeTab == ProjectTab.resources,
            onTap: () => onSelect(ProjectTab.resources),
          ),
        ],
      ),
    );
  }
}

class _TabButton extends StatelessWidget {
  const _TabButton({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        decoration: BoxDecoration(
          border: Border(
            bottom: BorderSide(
              color: selected ? AppColors.primary : Colors.transparent,
              width: 2,
            ),
          ),
        ),
        child: Text(
          label,
          style: TextStyle(
            fontSize: 14,
            fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
            color: selected ? AppColors.primary : AppColors.textBody,
          ),
        ),
      ),
    );
  }
}

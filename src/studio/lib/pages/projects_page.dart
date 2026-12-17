import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../models/project.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';

import '../widgets/page_container.dart';
import '../widgets/page_header.dart';
import '../widgets/state_views.dart';
import '../widgets/table_card.dart';

class ProjectsPage extends StatefulWidget {
  const ProjectsPage({
    super.key,
    required this.organizationId,
    required this.projectRepository,
  });

  final String organizationId;
  final ProjectRepository projectRepository;

  @override
  State<ProjectsPage> createState() => _ProjectsPageState();
}

class _ProjectsPageState extends State<ProjectsPage> {
  late Future<List<Project>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.projectRepository.listProjects(widget.organizationId);
  }

  @override
  void didUpdateWidget(covariant ProjectsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.projectRepository != widget.projectRepository) {
      _future = widget.projectRepository.listProjects(widget.organizationId);
    }
  }

  void _reload() {
    setState(() {
      _future = widget.projectRepository.listProjects(widget.organizationId);
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<List<Project>>(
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
        final projects = snapshot.data ?? const <Project>[];
        return PageContainer(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              PageHeader(
                title: '项目看板',
                subtitle: '管理当前组织中的项目。',
                trailing: FilledButton.icon(
                  onPressed: () =>
                      context.go(AppRoutes.projectNew(widget.organizationId)),
                  icon: const Icon(Icons.add, size: 18),
                  label: const Text('新建项目'),
                ),
              ),
              const SizedBox(height: 24),
              TableCard(
                emptyMessage: '当前组织还没有项目。点击右上角“新建项目”开始。',
                columns: const [
                  TableColumnSpec('名称', flex: 2),
                  TableColumnSpec('说明', flex: 3),
                  TableColumnSpec('分类', flex: 1),
                  TableColumnSpec('更新时间', flex: 2),
                ],
                rows: [
                  for (final project in projects)
                    TableRowData(
                      onTap: () => context.go(
                        AppRoutes.project(widget.organizationId, project.name),
                      ),
                      cells: [
                        Text(
                          project.name,
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w600,
                            color: AppColors.textPrimary,
                          ),
                        ),
                        Text(
                          project.description.isEmpty
                              ? '暂无说明'
                              : project.description,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textBody,
                          ),
                        ),
                        Text(
                          '${project.categoryCount}',
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textBody,
                          ),
                        ),
                        Text(
                          formatDateTime(project.updatedAt),
                          style: const TextStyle(
                            fontSize: 12,
                            color: AppColors.textSecondary,
                          ),
                        ),
                      ],
                    ),
                ],
              ),
            ],
          ),
        );
      },
    );
  }
}

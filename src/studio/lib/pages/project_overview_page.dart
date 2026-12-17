import 'package:flutter/material.dart';

import '../data/project_repository.dart';
import '../models/project.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';
import '../widgets/project_page_shell.dart';

class ProjectOverviewPage extends StatelessWidget {
  const ProjectOverviewPage({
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
      activeTab: ProjectTab.overview,
      projectRepository: projectRepository,
      builder: (context, project) => _ProjectOverviewContent(project: project),
    );
  }
}

class _ProjectOverviewContent extends StatelessWidget {
  const _ProjectOverviewContent({required this.project});

  final Project project;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('概览', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 16),
            _InfoRow(label: '名称', value: project.name),
            _InfoRow(label: '标题', value: project.title),
            _InfoRow(
              label: '说明',
              value: project.description.isEmpty ? '暂无说明' : project.description,
            ),
            _InfoRow(label: '创建时间', value: formatDateTime(project.createdAt)),
            _InfoRow(label: '更新时间', value: formatDateTime(project.updatedAt)),
            const SizedBox(height: 8),
            const Text(
              '元数据',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: AppColors.textSecondary,
              ),
            ),
            const SizedBox(height: 8),
            if (project.metadata.isEmpty)
              const Text(
                '暂无元数据',
                style: TextStyle(fontSize: 14, color: AppColors.textSecondary),
              )
            else
              for (final entry in project.metadata.entries)
                _InfoRow(label: entry.key, value: entry.value),
          ],
        ),
      ),
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 120,
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
          ),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(
                fontSize: 14,
                height: 1.5,
                color: AppColors.textBody,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

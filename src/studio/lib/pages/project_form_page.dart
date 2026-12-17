import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../theme/app_theme.dart';
import '../widgets/page_container.dart';
import '../widgets/page_header.dart';

class ProjectFormPage extends StatefulWidget {
  const ProjectFormPage({
    super.key,
    required this.organizationId,
    required this.projectRepository,
  });

  final String organizationId;
  final ProjectRepository projectRepository;

  @override
  State<ProjectFormPage> createState() => _ProjectFormPageState();
}

class _ProjectFormPageState extends State<ProjectFormPage> {
  final GlobalKey<FormState> _formKey = GlobalKey<FormState>();
  final TextEditingController _nameController = TextEditingController();
  final TextEditingController _titleController = TextEditingController();
  final TextEditingController _descriptionController = TextEditingController();
  bool _submitting = false;
  String? _submitError;

  @override
  void dispose() {
    _nameController.dispose();
    _titleController.dispose();
    _descriptionController.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) {
      return;
    }
    setState(() {
      _submitting = true;
      _submitError = null;
    });
    final messenger = ScaffoldMessenger.of(context);
    try {
      final project = await widget.projectRepository.createProject(
        widget.organizationId,
        name: _nameController.text.trim(),
        title: _titleController.text.trim(),
        description: _descriptionController.text.trim(),
      );
      if (!mounted) {
        return;
      }
      messenger.showSnackBar(SnackBar(content: Text('已创建项目 ${project.title}')));
      context.go(AppRoutes.project(widget.organizationId, project.name));
    } catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _submitting = false;
        _submitError = repositoryErrorMessage(error);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return PageContainer(
      maxWidth: 720,
      child: Form(
        key: _formKey,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const PageHeader(title: '新建项目', subtitle: '创建后会进入项目详情页。'),
            const SizedBox(height: 24),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    TextFormField(
                      key: const ValueKey('projectNameField'),
                      controller: _nameController,
                      decoration: const InputDecoration(
                        labelText: '名称',
                        helperText: '项目标识，只能包含小写字母、数字和连字符',
                        border: OutlineInputBorder(),
                      ),
                      validator: (value) {
                        final trimmed = (value ?? '').trim();
                        if (trimmed.isEmpty) {
                          return '请输入项目名称';
                        }
                        if (!RegExp(
                          r'^[a-z0-9][a-z0-9-]*$',
                        ).hasMatch(trimmed)) {
                          return '只能包含小写字母、数字和连字符，且以字母或数字开头';
                        }
                        return null;
                      },
                    ),
                    const SizedBox(height: 16),
                    TextFormField(
                      key: const ValueKey('projectTitleField'),
                      controller: _titleController,
                      decoration: const InputDecoration(
                        labelText: '标题',
                        border: OutlineInputBorder(),
                      ),
                      validator: (value) {
                        if ((value ?? '').trim().isEmpty) {
                          return '请输入项目标题';
                        }
                        return null;
                      },
                    ),
                    const SizedBox(height: 16),
                    TextFormField(
                      key: const ValueKey('projectDescriptionField'),
                      controller: _descriptionController,
                      minLines: 2,
                      maxLines: 4,
                      decoration: const InputDecoration(
                        labelText: '说明',
                        border: OutlineInputBorder(),
                      ),
                    ),
                    if (_submitError != null) ...[
                      const SizedBox(height: 12),
                      Text(
                        _submitError!,
                        style: const TextStyle(
                          fontSize: 14,
                          color: AppColors.warning,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: 20),
            Row(
              children: [
                OutlinedButton(
                  onPressed: _submitting
                      ? null
                      : () => context.go(AppRoutes.projects(widget.organizationId)),
                  child: const Text('取消'),
                ),
                const Spacer(),
                FilledButton(
                  key: const ValueKey('projectSubmitButton'),
                  onPressed: _submitting ? null : _submit,
                  child: _submitting
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Text('创建项目'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

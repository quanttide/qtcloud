import 'package:flutter/material.dart';

import '../theme/app_theme.dart';

class TableColumnSpec {
  const TableColumnSpec(this.label, {this.flex = 1});

  final String label;
  final int flex;
}

class TableRowData {
  const TableRowData({required this.cells, this.onTap});

  final List<Widget> cells;
  final VoidCallback? onTap;
}

/// 简洁列表表格：列宽按 flex 分配，整行可点击。
class TableCard extends StatelessWidget {
  const TableCard({
    super.key,
    required this.columns,
    required this.rows,
    this.emptyMessage,
  });

  final List<TableColumnSpec> columns;
  final List<TableRowData> rows;
  final String? emptyMessage;

  @override
  Widget build(BuildContext context) {
    if (rows.isEmpty) {
      return Card(
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Text(
            emptyMessage ?? '暂无数据',
            style: const TextStyle(
              fontSize: 14,
              height: 1.5,
              color: AppColors.textSecondary,
            ),
          ),
        ),
      );
    }
    return Card(
      clipBehavior: Clip.antiAlias,
      child: Column(
        children: [
          Container(
            color: const Color(0xFFF9FAFB),
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            child: Row(
              children: [
                for (var index = 0; index < columns.length; index++) ...[
                  if (index > 0) const SizedBox(width: 12),
                  Expanded(
                    flex: columns[index].flex,
                    child: Text(
                      columns[index].label,
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
          const Divider(height: 1),
          for (var rowIndex = 0; rowIndex < rows.length; rowIndex++) ...[
            if (rowIndex > 0) const Divider(height: 1),
            _TableRow(row: rows[rowIndex], columns: columns),
          ],
        ],
      ),
    );
  }
}

class _TableRow extends StatelessWidget {
  const _TableRow({required this.row, required this.columns});

  final TableRowData row;
  final List<TableColumnSpec> columns;

  @override
  Widget build(BuildContext context) {
    final content = Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
      child: Row(
        children: [
          for (var index = 0; index < columns.length; index++) ...[
            if (index > 0) const SizedBox(width: 12),
            Expanded(
              flex: columns[index].flex,
              child: index < row.cells.length
                  ? row.cells[index]
                  : const SizedBox.shrink(),
            ),
          ],
        ],
      ),
    );
    if (row.onTap == null) {
      return content;
    }
    return InkWell(onTap: row.onTap, child: content);
  }
}

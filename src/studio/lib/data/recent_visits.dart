import 'package:flutter/foundation.dart';

import '../models/product.dart';

class RecentVisit {
  const RecentVisit({required this.product, required this.visitedAt});

  final Product product;
  final DateTime visitedAt;
}

/// 最近访问只保留在本次会话内存中，不做持久化。
class RecentVisitsController extends ChangeNotifier {
  static const int _maxPerTenant = 8;

  final Map<String, List<RecentVisit>> _visitsByTenant =
      <String, List<RecentVisit>>{};

  List<RecentVisit> forTenant(String tenantId) {
    return List.unmodifiable(
      _visitsByTenant[tenantId] ?? const <RecentVisit>[],
    );
  }

  void record(String tenantId, Product product, {DateTime? now}) {
    if (!product.isLive) {
      return;
    }
    final visits = _visitsByTenant.putIfAbsent(tenantId, () => <RecentVisit>[]);
    visits.removeWhere((visit) => visit.product.id == product.id);
    visits.insert(
      0,
      RecentVisit(product: product, visitedAt: now ?? DateTime.now()),
    );
    if (visits.length > _maxPerTenant) {
      visits.removeRange(_maxPerTenant, visits.length);
    }
    notifyListeners();
  }

  void clearTenant(String tenantId) {
    if (_visitsByTenant.remove(tenantId) != null) {
      notifyListeners();
    }
  }
}

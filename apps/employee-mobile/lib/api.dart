import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

import 'models.dart';

const apiBase = String.fromEnvironment(
  'API_URL',
  defaultValue: 'http://10.0.2.2:8080/api/v1',
);

class ApiException implements Exception {
  const ApiException(this.message, {this.statusCode});

  final String message;
  final int? statusCode;

  @override
  String toString() => message;
}

class Api {
  Api._();

  static Future<void> Function()? onUnauthorized;
  static final http.Client _client = http.Client();

  static Future<String?> token() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('accessToken');
  }

  static Future<Map<String, dynamic>> _request(
    String path, {
    String method = 'GET',
    Map<String, Object?>? body,
    bool authenticated = true,
    Map<String, String>? query,
  }) async {
    final base = Uri.parse('${apiBase.replaceFirst(RegExp(r'/+$'), '')}/');
    final cleanPath = path.startsWith('/') ? path.substring(1) : path;
    final uri = base.resolve(cleanPath).replace(queryParameters: query);
    final headers = <String, String>{'Accept': 'application/json'};
    if (body != null) headers['Content-Type'] = 'application/json';
    if (authenticated) {
      final accessToken = await token();
      if (accessToken == null || accessToken.isEmpty) {
        throw const ApiException('Your session has expired. Please sign in again.', statusCode: 401);
      }
      headers['Authorization'] = 'Bearer $accessToken';
    }

    late final http.Response response;
    try {
      final request = http.Request(method, uri)..headers.addAll(headers);
      if (body != null) request.body = jsonEncode(body);
      final streamed = await _client.send(request).timeout(const Duration(seconds: 30));
      response = await http.Response.fromStream(streamed);
    } on ApiException {
      rethrow;
    } catch (error) {
      throw ApiException('Could not reach the server. Check your connection and try again. ($error)');
    }

    Map<String, dynamic> data = {};
    if (response.body.isNotEmpty) {
      try {
        final decoded = jsonDecode(response.body);
        if (decoded is Map<String, dynamic>) data = decoded;
      } on FormatException {
        if (response.statusCode < 400) {
          throw const ApiException('The server returned an invalid response.');
        }
      }
    }
    if (response.statusCode == 401 && authenticated) {
      await logout();
      await onUnauthorized?.call();
      throw const ApiException('Your session has expired. Please sign in again.', statusCode: 401);
    }
    if (response.statusCode >= 400) {
      final error = data['error']?.toString() ?? data['message']?.toString();
      throw ApiException(
        error?.isNotEmpty == true ? error! : 'Request failed (${response.statusCode}).',
        statusCode: response.statusCode,
      );
    }
    return data;
  }

  static Future<Map<String, dynamic>> _get(String path, {Map<String, String>? query}) =>
      _request(path, query: query);

  static Future<Map<String, dynamic>> _send(
    String path,
    String method, [
    Map<String, Object?>? body,
  ]) =>
      _request(path, method: method, body: body);

  static Future<AdminUser> login(String identifier, String password) async {
    final data = await _request(
      '/auth/login',
      method: 'POST',
      authenticated: false,
      body: {'identifier': identifier, 'password': password},
    );
    final accessToken = data['accessToken']?.toString() ?? '';
    final userJson = data['user'];
    if (accessToken.isEmpty || userJson is! Map<String, dynamic>) {
      throw const ApiException('The server returned incomplete sign-in details.');
    }
    final user = AdminUser.fromJson(userJson);
    if (!{'admin', 'owner', 'coordinator', 'accountant'}.contains(user.role)) {
      await logout();
      throw const ApiException('This app is for admin users only. Sign in with an admin account.');
    }
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('accessToken', accessToken);
    if (data['refreshToken'] is String) {
      await prefs.setString('refreshToken', data['refreshToken'] as String);
    }
    await prefs.setString('user', jsonEncode(userJson));
    return user;
  }

  static Future<AdminUser?> savedUser() async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString('user');
    if (raw == null || prefs.getString('accessToken') == null) return null;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      final user = AdminUser.fromJson(decoded);
      return {'admin', 'owner', 'coordinator', 'accountant'}.contains(user.role) ? user : null;
    } on FormatException {
      return null;
    }
  }

  static Future<void> logout() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove('accessToken');
    await prefs.remove('refreshToken');
    await prefs.remove('user');
  }

  static Future<DashboardData> dashboard() async =>
      DashboardData.fromJson(await _get('/dashboard'));

  static Future<List<Site>> listSites({
    String search = '',
    String status = '',
    String startDate = '',
    String endDate = '',
  }) async {
    final query = <String, String>{
      'page': '1',
      'pageSize': '1000',
      'sort': 'completionDate',
      'order': 'desc',
    };
    if (search.trim().isNotEmpty) query['q'] = search.trim();
    if (status.isNotEmpty) query['status'] = status;
    if (startDate.isNotEmpty) query['startDate'] = startDate;
    if (endDate.isNotEmpty) query['endDate'] = endDate;
    final data = await _get('/sites', query: query);
    return (data['sites'] as List? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(Site.fromJson)
        .toList();
  }

  static Future<void> saveSite(Map<String, Object?> body, {String? id}) async {
    await _send(id == null ? '/sites' : '/sites/$id', id == null ? 'POST' : 'PUT', body);
  }

  static Future<void> deleteSite(String id) async {
    await _send('/sites/$id', 'DELETE');
  }

  static Future<Map<String, Object?>> siteDetail(String id) async {
    final data = await _get('/sites/$id');
    final siteJson = data['site'];
    if (siteJson is! Map<String, dynamic>) {
      throw const ApiException('Site details were not available.');
    }
    return {
      'site': Site.fromJson(siteJson),
      'team': (data['team'] as List? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(TeamMember.fromJson)
          .toList(),
      'history': (data['history'] as List? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(SiteHistory.fromJson)
          .toList(),
    };
  }

  static Future<List<Employee>> listEmployees() async {
    final data = await _get('/employees', query: {'page': '1', 'pageSize': '1000'});
    return (data['employees'] as List? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(Employee.fromJson)
        .toList();
  }

  static Future<void> saveEmployee(Map<String, Object?> body, {String? id}) async {
    await _send(id == null ? '/employees' : '/employees/$id', id == null ? 'POST' : 'PUT', body);
  }

  static Future<void> deleteEmployee(String id) async {
    await _send('/employees/$id', 'DELETE');
  }

  static Future<List<RateCard>> listRateCards() async {
    final data = await _get('/rate-templates');
    return (data['templates'] as List? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(RateCard.fromJson)
        .toList();
  }

  static Future<void> saveRateCard(
    String name,
    List<RateRule> rules, {
    String? id,
  }) async {
    await _send(
      id == null ? '/rate-templates' : '/rate-templates/$id',
      id == null ? 'POST' : 'PUT',
      {'name': name, 'rules': rules.map((rule) => rule.toJson()).toList()},
    );
  }

  static Future<void> deleteRateCard(String id) async {
    await _send('/rate-templates/$id', 'DELETE');
  }

  static Future<List<Payment>> listPayments({String search = ''}) async {
    final query = <String, String>{'page': '1', 'pageSize': '1000'};
    if (search.trim().isNotEmpty) query['q'] = search.trim();
    final data = await _get('/payments', query: query);
    return (data['payments'] as List? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(Payment.fromJson)
        .toList();
  }

  static Future<void> savePayment(Map<String, Object?> body, {String? id}) async {
    await _send(id == null ? '/payments' : '/payments/$id', id == null ? 'POST' : 'PUT', body);
  }

  static Future<void> deletePayment(String id) async {
    await _send('/payments/$id', 'DELETE');
  }

  static Future<List<EarningsRow>> reportEarnings() async {
    final data = await _get('/reports/earnings');
    return (data['rows'] as List? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(EarningsRow.fromJson)
        .toList();
  }

  static Future<void> assignSite(
    String siteId, {
    required String rateVersionId,
    required List<String> installerIds,
    required List<String> helperIds,
    required List<int> installerEarningsPaise,
    required List<int> helperEarningsPaise,
  }) async {
    await _send('/sites/$siteId/assign', 'POST', {
      'templateVersionId': rateVersionId,
      'installerId': installerIds.first,
      'installerIds': installerIds,
      'helperIds': helperIds,
      'installerEarningsPaise': installerEarningsPaise,
      'helperEarningsPaise': helperEarningsPaise,
    });
  }

  static Future<void> siteAction(String siteId, String action, {Map<String, Object?> body = const {}}) async {
    await _send('/sites/$siteId/$action', 'POST', body);
  }
}

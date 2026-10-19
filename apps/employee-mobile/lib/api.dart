import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

const apiBase = String.fromEnvironment(
  'API_URL',
  defaultValue: 'http://10.0.2.2:8080/api/v1',
);

class Api {
  static Future<String?> token() async {
    final p = await SharedPreferences.getInstance();
    return p.getString('accessToken');
  }

  static Future<Map<String, dynamic>> post(String path, Map<String, dynamic> body, {bool auth = false}) async {
    final headers = {'Content-Type': 'application/json'};
    if (auth) {
      final t = await token();
      if (t != null) headers['Authorization'] = 'Bearer $t';
    }
    final res = await http.post(Uri.parse('$apiBase$path'), headers: headers, body: jsonEncode(body));
    final data = jsonDecode(res.body.isEmpty ? '{}' : res.body);
    if (res.statusCode >= 400) {
      throw Exception(data['error'] ?? res.body);
    }
    return data as Map<String, dynamic>;
  }

  static Future<Map<String, dynamic>> get(String path) async {
    final t = await token();
    final res = await http.get(Uri.parse('$apiBase$path'), headers: {
      'Authorization': 'Bearer $t',
    });
    final data = jsonDecode(res.body.isEmpty ? '{}' : res.body);
    if (res.statusCode >= 400) {
      throw Exception(data['error'] ?? res.body);
    }
    return data as Map<String, dynamic>;
  }

  static Future<void> login(String identifier, String password) async {
    final data = await post('/auth/login', {'identifier': identifier, 'password': password});
    final p = await SharedPreferences.getInstance();
    await p.setString('accessToken', data['accessToken'] as String);
    await p.setString('user', jsonEncode(data['user']));
  }

  static Future<void> logout() async {
    final p = await SharedPreferences.getInstance();
    await p.clear();
  }
}

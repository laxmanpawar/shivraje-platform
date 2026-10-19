import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:url_launcher/url_launcher.dart';
import 'api.dart';

void main() {
  runApp(const ShivrajeApp());
}

class ShivrajeApp extends StatelessWidget {
  const ShivrajeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Shivraje',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF0B3D66), primary: const Color(0xFF0B3D66)),
        useMaterial3: true,
      ),
      home: const Gate(),
    );
  }
}

class Gate extends StatefulWidget {
  const Gate({super.key});
  @override
  State<Gate> createState() => _GateState();
}

class _GateState extends State<Gate> {
  bool? authed;
  @override
  void initState() {
    super.initState();
    SharedPreferences.getInstance().then((p) {
      setState(() => authed = p.getString('accessToken') != null);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (authed == null) return const Scaffold(body: Center(child: CircularProgressIndicator()));
    return authed! ? const Home() : const LoginPage();
  }
}

class LoginPage extends StatefulWidget {
  const LoginPage({super.key});
  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final id = TextEditingController(text: 'INST001');
  final pw = TextEditingController(text: 'ChangeMe@123');
  String? err;
  bool busy = false;

  Future<void> submit() async {
    setState(() {
      busy = true;
      err = null;
    });
    try {
      await Api.login(id.text.trim(), pw.text);
      if (!mounted) return;
      Navigator.pushReplacement(context, MaterialPageRoute(builder: (_) => const Home()));
    } catch (e) {
      setState(() => err = e.toString());
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            const Text('Shivraje Enterprises', style: TextStyle(fontSize: 22, fontWeight: FontWeight.bold, color: Color(0xFF0B3D66))),
            const SizedBox(height: 8),
            const Text('Mobile number or employee code'),
            TextField(controller: id, decoration: const InputDecoration(labelText: 'Identifier')),
            TextField(controller: pw, obscureText: true, decoration: const InputDecoration(labelText: 'Password')),
            if (err != null) Text(err!, style: const TextStyle(color: Colors.red)),
            const SizedBox(height: 12),
            FilledButton(onPressed: busy ? null : submit, child: const Text('Sign in')),
          ],
        ),
      ),
    );
  }
}

class Home extends StatefulWidget {
  const Home({super.key});
  @override
  State<Home> createState() => _HomeState();
}

class _HomeState extends State<Home> {
  int tab = 0;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(tab == 0 ? 'Assigned sites' : 'My ledger'),
        actions: [
          IconButton(
            onPressed: () async {
              await Api.logout();
              if (!context.mounted) return;
              Navigator.pushReplacement(context, MaterialPageRoute(builder: (_) => const LoginPage()));
            },
            icon: const Icon(Icons.logout),
          )
        ],
      ),
      body: tab == 0 ? const SiteList() : const LedgerView(),
      bottomNavigationBar: NavigationBar(
        selectedIndex: tab,
        onDestinationSelected: (i) => setState(() => tab = i),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.wb_sunny_outlined), label: 'Sites'),
          NavigationDestination(icon: Icon(Icons.account_balance_wallet_outlined), label: 'Ledger'),
        ],
      ),
    );
  }
}

class SiteList extends StatefulWidget {
  const SiteList({super.key});
  @override
  State<SiteList> createState() => _SiteListState();
}

class _SiteListState extends State<SiteList> {
  List sites = [];
  String? err;

  Future<void> load() async {
    try {
      final d = await Api.get('/me/sites');
      setState(() => sites = (d['sites'] as List?) ?? []);
    } catch (e) {
      setState(() => err = e.toString());
    }
  }

  @override
  void initState() {
    super.initState();
    load();
  }

  @override
  Widget build(BuildContext context) {
    if (err != null) return Center(child: Text(err!));
    if (sites.isEmpty) return const Center(child: Text('No assigned open sites'));
    return RefreshIndicator(
      onRefresh: load,
      child: ListView.builder(
        itemCount: sites.length,
        itemBuilder: (_, i) {
          final s = sites[i] as Map<String, dynamic>;
          return ListTile(
            title: Text('${s['projectNo'] ?? ''} · ${s['beneficiaryName']}'),
            subtitle: Text('${s['status']} · ${s['capacity'] ?? ''} · est. ₹${((s['estimatedEarningPaise'] ?? 0) as num) / 100}'),
            onTap: () => Navigator.push(context, MaterialPageRoute(builder: (_) => SitePage(id: s['id'] as String))),
          );
        },
      ),
    );
  }
}

class SitePage extends StatefulWidget {
  final String id;
  const SitePage({super.key, required this.id});
  @override
  State<SitePage> createState() => _SitePageState();
}

class _SitePageState extends State<SitePage> {
  Map<String, dynamic>? data;
  String? err;
  final reason = TextEditingController();
  final date = TextEditingController();

  Future<void> load() async {
    try {
      final d = await Api.get('/sites/${widget.id}');
      setState(() => data = d);
    } catch (e) {
      setState(() => err = e.toString());
    }
  }

  Future<void> act(String path, Map<String, dynamic> body) async {
    try {
      await Api.post('/sites/${widget.id}/$path', body, auth: true);
      await load();
    } catch (e) {
      setState(() => err = e.toString());
    }
  }

  @override
  void initState() {
    super.initState();
    load();
  }

  @override
  Widget build(BuildContext context) {
    if (data == null) return Scaffold(appBar: AppBar(), body: Center(child: err == null ? const CircularProgressIndicator() : Text(err!)));
    final site = data!['site'] as Map<String, dynamic>;
    final team = (data!['team'] as List?) ?? [];
    final status = site['status'] as String? ?? '';
    return Scaffold(
      appBar: AppBar(title: Text(site['beneficiaryName'] ?? 'Site')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text('Project ${site['projectNo']} · ${site['beneficiaryId']}'),
          Text('${site['address']}, ${site['city']}'),
          Text('Aging ${site['aging'] ?? '—'} · $status'),
          TextButton(
            onPressed: () {
              final q = Uri.encodeComponent('${site['address'] ?? ''} ${site['city'] ?? ''}');
              launchUrl(Uri.parse('https://www.google.com/maps/search/?api=1&query=$q'));
            },
            child: const Text('Navigate'),
          ),
          const SizedBox(height: 8),
          const Text('Team (estimated — not paid until admin approval)', style: TextStyle(fontWeight: FontWeight.w600)),
          ...team.map((t) {
            final m = t as Map<String, dynamic>;
            return ListTile(
              dense: true,
              title: Text('${m['role']} · ${m['fullName']}'),
              trailing: Text('₹${((m['earningPaise'] ?? 0) as num) / 100}'),
            );
          }),
          if (err != null) Text(err!, style: const TextStyle(color: Colors.red)),
          if (status == 'ASSIGNED')
            FilledButton(onPressed: () => act('start', {}), child: const Text('Start installation')),
          if (status == 'IN_PROGRESS') ...[
            TextField(controller: date, decoration: const InputDecoration(labelText: 'Completion date YYYY-MM-DD')),
            FilledButton(onPressed: () => act('complete', {'completionDate': date.text}), child: const Text('Mark completed')),
            TextField(controller: reason, decoration: const InputDecoration(labelText: 'Block reason')),
            OutlinedButton(onPressed: () => act('block', {'reason': reason.text}), child: const Text('Mark blocked')),
          ],
          if (status == 'BLOCKED') ...[
            TextField(controller: reason, decoration: const InputDecoration(labelText: 'Resume note')),
            FilledButton(onPressed: () => act('resume', {'reason': reason.text}), child: const Text('Resume work')),
          ],
        ],
      ),
    );
  }
}

class LedgerView extends StatefulWidget {
  const LedgerView({super.key});
  @override
  State<LedgerView> createState() => _LedgerViewState();
}

class _LedgerViewState extends State<LedgerView> {
  Map<String, dynamic>? data;
  String? err;
  @override
  void initState() {
    super.initState();
    Api.get('/me/ledger').then((d) => setState(() => data = d)).catchError((e) => setState(() => err = e.toString()));
  }

  @override
  Widget build(BuildContext context) {
    if (data == null) return Center(child: err == null ? const CircularProgressIndicator() : Text(err!));
    final entries = (data!['entries'] as List?) ?? [];
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text('Balance ₹${((data!['balancePaise'] ?? 0) as num) / 100}', style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold)),
        const SizedBox(height: 8),
        const Text('Approved earnings and payments only'),
        ...entries.map((e) {
          final m = e as Map<String, dynamic>;
          return ListTile(
            title: Text('${m['type']} · ${m['description']}'),
            trailing: Text('₹${((m['amountPaise'] ?? 0) as num) / 100}'),
          );
        }),
      ],
    );
  }
}

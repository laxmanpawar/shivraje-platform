import 'package:flutter/material.dart';

import 'admin_screens.dart';
import 'admin_widgets.dart';
import 'api.dart';
import 'models.dart';

const _navy = Color(0xFF123B5D);
const _canvas = Color(0xFFF4F7FA);

void main() => runApp(const ShivrajeAdminApp());

class ShivrajeAdminApp extends StatelessWidget {
  const ShivrajeAdminApp({super.key});

  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'Shivraje Admin',
        debugShowCheckedModeBanner: false,
        theme: ThemeData(
          useMaterial3: true,
          colorScheme: ColorScheme.fromSeed(seedColor: _navy, surface: _canvas),
          scaffoldBackgroundColor: _canvas,
          appBarTheme: const AppBarTheme(
            backgroundColor: _canvas,
            foregroundColor: _navy,
            surfaceTintColor: Colors.transparent,
            elevation: 0,
          ),
          cardTheme: CardThemeData(
            color: Colors.white,
            elevation: 0,
            margin: EdgeInsets.zero,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(18),
              side: const BorderSide(color: Color(0xFFE4EAF0)),
            ),
          ),
          inputDecorationTheme: InputDecorationTheme(
            filled: true,
            fillColor: Colors.white,
            border: OutlineInputBorder(
              borderRadius: BorderRadius.circular(12),
              borderSide: const BorderSide(color: Color(0xFFDDE5EC)),
            ),
            enabledBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(12),
              borderSide: const BorderSide(color: Color(0xFFDDE5EC)),
            ),
            contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 13),
          ),
          filledButtonTheme: FilledButtonThemeData(
            style: FilledButton.styleFrom(
              backgroundColor: _navy,
              foregroundColor: Colors.white,
              minimumSize: const Size(48, 48),
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
            ),
          ),
          outlinedButtonTheme: OutlinedButtonThemeData(
            style: OutlinedButton.styleFrom(
              minimumSize: const Size(44, 44),
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
            ),
          ),
        ),
        home: const Gate(),
      );
}

class Gate extends StatefulWidget {
  const Gate({super.key});

  @override
  State<Gate> createState() => _GateState();
}

class _GateState extends State<Gate> {
  AdminUser? _user;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    Api.onUnauthorized = () async {
      if (mounted) setState(() => _user = null);
    };
    _restoreSession();
  }

  Future<void> _restoreSession() async {
    final user = await Api.savedUser();
    if (mounted) setState(() {
      _user = user;
      _loading = false;
    });
  }

  Future<void> _signOut() async {
    await Api.logout();
    if (mounted) setState(() => _user = null);
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (_user == null) {
      return LoginScreen(onSignedIn: (user) => setState(() => _user = user));
    }
    return AdminShell(user: _user!, onSignOut: _signOut);
  }
}

class LoginScreen extends StatefulWidget {
  const LoginScreen({required this.onSignedIn, super.key});

  final ValueChanged<AdminUser> onSignedIn;

  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  final _formKey = GlobalKey<FormState>();
  final _identifier = TextEditingController();
  final _password = TextEditingController();
  bool _busy = false;
  bool _hidePassword = true;
  String? _error;

  @override
  void dispose() {
    _identifier.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final user = await Api.login(_identifier.text.trim(), _password.text);
      widget.onSignedIn(user);
    } catch (error) {
      if (mounted) setState(() => _error = error.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: BoxConstraints(maxWidth: width > 600 ? 440 : 480),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(28),
                  child: Form(
                    key: _formKey,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Container(
                          height: 60,
                          width: 60,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            color: const Color(0xFFE9F0F6),
                            borderRadius: BorderRadius.circular(18),
                          ),
                          child: const Icon(Icons.admin_panel_settings_outlined, color: _navy, size: 32),
                        ),
                        const SizedBox(height: 22),
                        Text('Shivraje Admin', style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w800)),
                        const SizedBox(height: 6),
                        Text('Sign in to manage sites, employees and payments.', style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: Colors.blueGrey)),
                        const SizedBox(height: 24),
                        TextFormField(
                          controller: _identifier,
                          textInputAction: TextInputAction.next,
                          autofillHints: const [AutofillHints.username],
                          decoration: const InputDecoration(labelText: 'Mobile number or employee code', prefixIcon: Icon(Icons.person_outline)),
                          validator: (value) => (value ?? '').trim().isEmpty ? 'Enter your account identifier' : null,
                        ),
                        const SizedBox(height: 14),
                        TextFormField(
                          controller: _password,
                          obscureText: _hidePassword,
                          onFieldSubmitted: (_) => _submit(),
                          autofillHints: const [AutofillHints.password],
                          decoration: InputDecoration(
                            labelText: 'Password',
                            prefixIcon: const Icon(Icons.lock_outline),
                            suffixIcon: IconButton(
                              onPressed: () => setState(() => _hidePassword = !_hidePassword),
                              icon: Icon(_hidePassword ? Icons.visibility_outlined : Icons.visibility_off_outlined),
                            ),
                          ),
                          validator: (value) => (value ?? '').isEmpty ? 'Enter your password' : null,
                        ),
                        if (_error != null) ...[
                          const SizedBox(height: 14),
                          InlineError(message: _error!),
                        ],
                        const SizedBox(height: 20),
                        FilledButton(
                          onPressed: _busy ? null : _submit,
                          child: _busy
                              ? const SizedBox.square(dimension: 20, child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white))
                              : const Text('Sign in'),
                        ),
                        const SizedBox(height: 14),
                        Text('Admin accounts only', textAlign: TextAlign.center, style: Theme.of(context).textTheme.labelMedium?.copyWith(color: Colors.blueGrey)),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class AdminShell extends StatefulWidget {
  const AdminShell({required this.user, required this.onSignOut, super.key});

  final AdminUser user;
  final Future<void> Function() onSignOut;

  @override
  State<AdminShell> createState() => _AdminShellState();
}

class _AdminShellState extends State<AdminShell> {
  int _selectedIndex = 0;

  List<_Destination> get _destinations {
    if (widget.user.role == 'accountant') {
      return const [
        _Destination('Finance', Icons.payments_outlined),
      ];
    }
    return [
      const _Destination('Overview', Icons.space_dashboard_outlined),
      const _Destination('Sites', Icons.location_city_outlined),
      const _Destination('Employees', Icons.groups_outlined),
      const _Destination('Rate cards', Icons.price_change_outlined),
      if (widget.user.role == 'owner' || widget.user.role == 'admin') const _Destination('Finance', Icons.account_balance_wallet_outlined),
    ];
  }

  Widget _pageFor(_Destination destination) {
    switch (destination.label) {
      case 'Overview':
        return const DashboardScreen();
      case 'Sites':
        return SitesScreen(canApprove: widget.user.role == 'owner' || widget.user.role == 'admin');
      case 'Employees':
        return const EmployeesScreen();
      case 'Rate cards':
        return const RateCardsScreen();
      case 'Finance':
        return const FinanceScreen();
      default:
        return const SizedBox.shrink();
    }
  }

  Future<void> _confirmSignOut() async {
    final shouldSignOut = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Sign out?'),
        content: const Text('Your secure session will be cleared from this device.'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Sign out')),
        ],
      ),
    );
    if (shouldSignOut == true) await widget.onSignOut();
  }

  @override
  Widget build(BuildContext context) {
    final destinations = _destinations;
    if (_selectedIndex >= destinations.length) _selectedIndex = 0;
    final wide = MediaQuery.sizeOf(context).width >= 900;
    final page = _pageFor(destinations[_selectedIndex]);
    return Scaffold(
      appBar: AppBar(
        titleSpacing: 20,
        title: Row(
          children: [
            const Icon(Icons.water_drop_rounded, color: _navy),
            const SizedBox(width: 10),
            const Text('Shivraje'),
            const SizedBox(width: 10),
            Text('ADMIN', style: Theme.of(context).textTheme.labelSmall?.copyWith(letterSpacing: 1.2, color: Colors.blueGrey)),
          ],
        ),
        actions: [
          if (wide) ...[
            CircleAvatar(
              radius: 17,
              backgroundColor: const Color(0xFFE6EEF5),
              child: Text(widget.user.fullName.isEmpty ? 'A' : widget.user.fullName[0].toUpperCase(), style: const TextStyle(color: _navy, fontWeight: FontWeight.bold)),
            ),
            const SizedBox(width: 9),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 180),
              child: Text(widget.user.fullName, overflow: TextOverflow.ellipsis),
            ),
          ],
          IconButton(tooltip: 'Sign out', onPressed: _confirmSignOut, icon: const Icon(Icons.logout)),
          const SizedBox(width: 8),
        ],
      ),
      body: Row(
        children: [
          if (wide)
            NavigationRail(
              selectedIndex: _selectedIndex,
              onDestinationSelected: (value) => setState(() => _selectedIndex = value),
              labelType: NavigationRailLabelType.all,
              backgroundColor: Colors.white,
              destinations: [
                for (final item in destinations)
                  NavigationRailDestination(icon: Icon(item.icon), selectedIcon: Icon(item.icon), label: Text(item.label)),
              ],
            ),
          Expanded(child: page),
        ],
      ),
      bottomNavigationBar: wide
          ? null
          : NavigationBar(
              selectedIndex: _selectedIndex,
              onDestinationSelected: (value) => setState(() => _selectedIndex = value),
              destinations: [
                for (final item in destinations)
                  NavigationDestination(icon: Icon(item.icon), label: item.label),
              ],
            ),
    );
  }
}

class _Destination {
  const _Destination(this.label, this.icon);
  final String label;
  final IconData icon;
}

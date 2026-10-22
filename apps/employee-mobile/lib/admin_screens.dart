import 'dart:async';

import 'package:flutter/material.dart';

import 'api.dart';
import 'admin_widgets.dart';
import 'models.dart';

const _ink = Color(0xFF123B5D);
const _muted = Color(0xFF687989);
const _green = Color(0xFF18794E);

extension _IterableFirstOrNull<T> on Iterable<T> {
  T? get firstOrNull => isEmpty ? null : first;
}

String money(int paise) => '₹${(paise / 100).toStringAsFixed(2)}';

Widget _pageTitle(BuildContext context, String title, String subtitle) => Padding(
      padding: const EdgeInsets.only(bottom: 20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w800, color: _ink)),
          const SizedBox(height: 4),
          Text(subtitle, style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: _muted)),
        ],
      ),
    );

Widget _loading() => const Center(child: Padding(padding: EdgeInsets.all(32), child: CircularProgressIndicator()));

Widget _empty(String message, {IconData icon = Icons.inbox_outlined}) => Center(
      child: Padding(
        padding: const EdgeInsets.all(32),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 38, color: Colors.blueGrey.shade300),
            const SizedBox(height: 10),
            Text(message, textAlign: TextAlign.center, style: const TextStyle(color: _muted)),
          ],
        ),
      ),
    );

Widget _errorState(String message, VoidCallback retry) => Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.cloud_off_outlined, color: Color(0xFFB42318), size: 36),
            const SizedBox(height: 12),
            Text(message, textAlign: TextAlign.center),
            const SizedBox(height: 12),
            OutlinedButton.icon(onPressed: retry, icon: const Icon(Icons.refresh), label: const Text('Try again')),
          ],
        ),
      ),
    );

Widget _pill(String label, {Color color = _ink}) => Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(color: color.withOpacity(0.1), borderRadius: BorderRadius.circular(24)),
      child: Text(label.replaceAll('_', ' '), style: TextStyle(color: color, fontWeight: FontWeight.w700, fontSize: 11)),
    );

Color _statusColor(String status) => switch (status.toUpperCase()) {
      'APPROVED' => _green,
      'COMPLETED' => const Color(0xFF6750A4),
      'IN_PROGRESS' => const Color(0xFFB45309),
      'ASSIGNED' => const Color(0xFF1367A3),
      'BLOCKED' => const Color(0xFFB42318),
      'CANCELLED' => const Color(0xFF687989),
      _ => const Color(0xFF687989),
    };

class DashboardScreen extends StatefulWidget {
  const DashboardScreen({super.key});
  @override
  State<DashboardScreen> createState() => _DashboardScreenState();
}

class _DashboardScreenState extends State<DashboardScreen> {
  late Future<DashboardData> _future;

  @override
  void initState() {
    super.initState();
    _future = Api.dashboard();
  }

  void _reload() => setState(() => _future = Api.dashboard());

  @override
  Widget build(BuildContext context) => FutureBuilder<DashboardData>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
          if (!snapshot.hasData) return _loading();
          final data = snapshot.data!;
          return RefreshIndicator(
            onRefresh: () async => _reload(),
            child: ListView(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.fromLTRB(20, 20, 20, 30),
              children: [
                _pageTitle(context, 'Overview', 'Live site pipeline and workforce balances'),
                LayoutBuilder(
                  builder: (context, constraints) {
                    final columns = constraints.maxWidth > 940 ? 4 : constraints.maxWidth > 560 ? 2 : 2;
                    final cards = <_StatData>[
                      _StatData('All sites', data.totalSites, Icons.location_city_outlined, _ink),
                      _StatData('Assigned', data.assigned, Icons.assignment_ind_outlined, const Color(0xFF2473A6)),
                      _StatData('In progress', data.inProgress, Icons.construction_outlined, const Color(0xFFB45309)),
                      _StatData('Awaiting approval', data.completed, Icons.fact_check_outlined, const Color(0xFF6750A4)),
                      _StatData('Blocked', data.blocked, Icons.pause_circle_outline, const Color(0xFFB42318)),
                      _StatData('Approved', data.approved, Icons.verified_outlined, _green),
                      _StatData('Unassigned', data.unassigned, Icons.pending_actions_outlined, _muted),
                      _StatData('Delayed', data.delayed, Icons.warning_amber_outlined, const Color(0xFFB45309)),
                    ];
                    return GridView.builder(
                      shrinkWrap: true,
                      physics: const NeverScrollableScrollPhysics(),
                      itemCount: cards.length,
                      gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                        crossAxisCount: columns,
                        crossAxisSpacing: 12,
                        mainAxisSpacing: 12,
                        mainAxisExtent: 112,
                      ),
                      itemBuilder: (context, index) => _StatCard(data: cards[index]),
                    );
                  },
                ),
                const SizedBox(height: 18),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Site pipeline', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
                        const SizedBox(height: 14),
                        _PipelineRow(label: 'Unassigned', count: data.unassigned, total: data.totalSites, color: Colors.blueGrey),
                        _PipelineRow(label: 'Assigned', count: data.assigned, total: data.totalSites, color: const Color(0xFF2473A6)),
                        _PipelineRow(label: 'In progress', count: data.inProgress, total: data.totalSites, color: const Color(0xFFB45309)),
                        _PipelineRow(label: 'Pending approval', count: data.completed, total: data.totalSites, color: const Color(0xFF6750A4)),
                        _PipelineRow(label: 'Approved', count: data.approved, total: data.totalSites, color: _green),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 18),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Employee activity', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
                        const SizedBox(height: 8),
                        if (data.workforce.isEmpty)
                          _empty('No workforce activity yet.')
                        else
                          for (final person in data.workforce.take(12))
                            ListTile(
                              contentPadding: EdgeInsets.zero,
                              leading: CircleAvatar(backgroundColor: const Color(0xFFE9F0F6), child: Text(person.fullName.isEmpty ? '?' : person.fullName[0].toUpperCase(), style: const TextStyle(color: _ink))),
                              title: Text(person.fullName),
                              subtitle: Text('${person.assigned} assigned · ${person.completed} approved'),
                              trailing: Column(
                                mainAxisAlignment: MainAxisAlignment.center,
                                crossAxisAlignment: CrossAxisAlignment.end,
                                children: [
                                  Text(money(person.balancePaise), style: const TextStyle(fontWeight: FontWeight.bold)),
                                  Text('balance', style: Theme.of(context).textTheme.labelSmall?.copyWith(color: _muted)),
                                ],
                              ),
                            ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          );
        },
      );
}

class _StatData {
  const _StatData(this.label, this.value, this.icon, this.color);
  final String label;
  final int value;
  final IconData icon;
  final Color color;
}

class _StatCard extends StatelessWidget {
  const _StatCard({required this.data});
  final _StatData data;

  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Row(
            children: [
              Container(
                height: 42,
                width: 42,
                decoration: BoxDecoration(color: data.color.withOpacity(0.1), borderRadius: BorderRadius.circular(13)),
                child: Icon(data.icon, color: data.color),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('${data.value}', style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w800)),
                    Text(data.label, maxLines: 1, overflow: TextOverflow.ellipsis, style: Theme.of(context).textTheme.labelMedium?.copyWith(color: _muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      );
}

class _PipelineRow extends StatelessWidget {
  const _PipelineRow({required this.label, required this.count, required this.total, required this.color});
  final String label;
  final int count;
  final int total;
  final Color color;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.symmetric(vertical: 7),
        child: Row(
          children: [
            SizedBox(width: 132, child: Text(label, style: const TextStyle(fontSize: 13))),
            Expanded(
              child: ClipRRect(
                borderRadius: BorderRadius.circular(12),
                child: LinearProgressIndicator(
                  value: total == 0 ? 0 : count / total,
                  minHeight: 9,
                  color: color,
                  backgroundColor: const Color(0xFFE9EEF2),
                ),
              ),
            ),
            SizedBox(width: 42, child: Text('$count', textAlign: TextAlign.end, style: const TextStyle(fontWeight: FontWeight.bold))),
          ],
        ),
      );
}

enum _DateFilter { all, week, month, quarter, custom }

class SitesScreen extends StatefulWidget {
  const SitesScreen({required this.canApprove, super.key});
  final bool canApprove;
  @override
  State<SitesScreen> createState() => _SitesScreenState();
}

class _SitesScreenState extends State<SitesScreen> {
  final _search = TextEditingController();
  String _query = '';
  String _status = '';
  _DateFilter _period = _DateFilter.all;
  DateTime _seed = DateTime.now();
  DateTime? _customStart;
  DateTime? _customEnd;
  late Future<List<Site>> _future;
  String? _actionError;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  String _dateString(DateTime date) =>
      '${date.year.toString().padLeft(4, '0')}-${date.month.toString().padLeft(2, '0')}-${date.day.toString().padLeft(2, '0')}';

  (String, String) _bounds() {
    if (_period == _DateFilter.all) return ('', '');
    if (_period == _DateFilter.custom) {
      return (_customStart == null ? '' : _dateString(_customStart!), _customEnd == null ? '' : _dateString(_customEnd!));
    }
    var start = DateTime(_seed.year, _seed.month, _seed.day);
    late DateTime end;
    switch (_period) {
      case _DateFilter.week:
        start = start.subtract(Duration(days: start.weekday - DateTime.monday));
        end = start.add(const Duration(days: 6));
        break;
      case _DateFilter.month:
        start = DateTime(start.year, start.month);
        end = DateTime(start.year, start.month + 1, 0);
        break;
      case _DateFilter.quarter:
        final month = ((start.month - 1) ~/ 3) * 3 + 1;
        start = DateTime(start.year, month);
        end = DateTime(start.year, month + 3, 0);
        break;
      case _DateFilter.all:
      case _DateFilter.custom:
        end = start;
    }
    return (_dateString(start), _dateString(end));
  }

  Future<List<Site>> _load() {
    final (startDate, endDate) = _bounds();
    return Api.listSites(search: _query, status: _status, startDate: startDate, endDate: endDate);
  }

  void _reload() => setState(() => _future = _load());

  Future<void> _editSite([Site? site]) async {
    final result = await showDialog<Map<String, Object?>>(
      context: context,
      builder: (_) => _SiteForm(site: site),
    );
    if (result == null) return;
    try {
      await Api.saveSite(result, id: site?.id);
      if (!mounted) return;
      setState(() {
        _actionError = null;
        _future = _load();
      });
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(site == null ? 'Site created' : 'Site updated')),
      );
    } catch (error) {
      if (mounted) setState(() => _actionError = error.toString());
    }
  }

  Future<void> _deleteSite(Site site) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete site?'),
        content: Text(
          'Delete ${site.beneficiaryName}? Sites with assignment or payment history may not be removable.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await Api.deleteSite(site.id);
      if (mounted) setState(() {
        _actionError = null;
        _future = _load();
      });
    } catch (error) {
      if (mounted) setState(() => _actionError = error.toString());
    }
  }

  Future<void> _chooseDate({required bool start}) async {
    final current = start ? _customStart : _customEnd;
    final picked = await showDatePicker(
      context: context,
      initialDate: current ?? _seed,
      firstDate: DateTime(2000),
      lastDate: DateTime(2100),
    );
    if (picked == null) return;
    setState(() {
      if (start) {
        _customStart = picked;
      } else {
        _customEnd = picked;
      }
      if (_customStart == null || _customEnd == null || !_customStart!.isAfter(_customEnd!)) {
        _future = _load();
      }
    });
  }

  @override
  Widget build(BuildContext context) => Column(
        children: [
          Expanded(
            child: FutureBuilder<List<Site>>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
                if (!snapshot.hasData) return _loading();
                final sites = snapshot.data!;
                return RefreshIndicator(
                  onRefresh: () async => _reload(),
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
                    children: [
                      Row(
                        children: [
                          Expanded(
                            child: _pageTitle(
                              context,
                              'Sites',
                              'Search, review and manage field work',
                            ),
                          ),
                          IconButton.filledTonal(
                            tooltip: 'Add site',
                            onPressed: () => _editSite(),
                            icon: const Icon(Icons.add_location_alt_outlined),
                          ),
                        ],
                      ),
                      if (_actionError != null) ...[
                        InlineError(message: _actionError!),
                        const SizedBox(height: 10),
                      ],
                      TextField(
                        controller: _search,
                        textInputAction: TextInputAction.search,
                        onSubmitted: (value) => setState(() {
                          _query = value;
                          _future = _load();
                        }),
                        decoration: InputDecoration(
                          hintText: 'Search project, beneficiary or location',
                          prefixIcon: const Icon(Icons.search),
                          suffixIcon: IconButton(
                            tooltip: 'Search',
                            onPressed: () => setState(() {
                              _query = _search.text;
                              _future = _load();
                            }),
                            icon: const Icon(Icons.arrow_forward),
                          ),
                        ),
                      ),
                      const SizedBox(height: 12),
                      Wrap(
                        spacing: 10,
                        runSpacing: 10,
                        children: [
                          SizedBox(
                            width: 190,
                            child: DropdownButtonFormField<String>(
                              value: _status,
                              decoration: const InputDecoration(labelText: 'Status'),
                              items: const [
                                DropdownMenuItem(value: '', child: Text('All statuses')),
                                DropdownMenuItem(value: 'UNASSIGNED', child: Text('Unassigned')),
                                DropdownMenuItem(value: 'ASSIGNED', child: Text('Assigned')),
                                DropdownMenuItem(value: 'IN_PROGRESS', child: Text('In progress')),
                                DropdownMenuItem(value: 'BLOCKED', child: Text('Blocked')),
                                DropdownMenuItem(value: 'COMPLETED', child: Text('Pending approval')),
                                DropdownMenuItem(value: 'APPROVED', child: Text('Approved')),
                                DropdownMenuItem(value: 'CANCELLED', child: Text('Cancelled')),
                              ],
                              onChanged: (value) => setState(() {
                                _status = value ?? '';
                                _future = _load();
                              }),
                            ),
                          ),
                          SizedBox(
                            width: 170,
                            child: DropdownButtonFormField<_DateFilter>(
                              value: _period,
                              decoration: const InputDecoration(labelText: 'Completion dates'),
                              items: const [
                                DropdownMenuItem(value: _DateFilter.all, child: Text('All dates')),
                                DropdownMenuItem(value: _DateFilter.week, child: Text('Week of date')),
                                DropdownMenuItem(value: _DateFilter.month, child: Text('Month of date')),
                                DropdownMenuItem(value: _DateFilter.quarter, child: Text('Quarter of date')),
                                DropdownMenuItem(value: _DateFilter.custom, child: Text('Custom range')),
                              ],
                              onChanged: (value) => setState(() {
                                _period = value ?? _DateFilter.all;
                                _future = _load();
                              }),
                            ),
                          ),
                          if (_period == _DateFilter.week || _period == _DateFilter.month || _period == _DateFilter.quarter)
                            OutlinedButton.icon(
                              onPressed: () async {
                                final picked = await showDatePicker(context: context, initialDate: _seed, firstDate: DateTime(2000), lastDate: DateTime(2100));
                                if (picked != null) setState(() {
                                  _seed = picked;
                                  _future = _load();
                                });
                              },
                              icon: const Icon(Icons.calendar_month_outlined),
                              label: Text(_dateString(_seed)),
                            ),
                          if (_period == _DateFilter.custom) ...[
                            OutlinedButton.icon(onPressed: () => _chooseDate(start: true), icon: const Icon(Icons.event_outlined), label: Text(_customStart == null ? 'Start date' : _dateString(_customStart!))),
                            OutlinedButton.icon(onPressed: () => _chooseDate(start: false), icon: const Icon(Icons.event_outlined), label: Text(_customEnd == null ? 'End date' : _dateString(_customEnd!))),
                          ],
                        ],
                      ),
                      if (_period == _DateFilter.custom && _customStart != null && _customEnd != null && _customStart!.isAfter(_customEnd!))
                        const Padding(
                          padding: EdgeInsets.only(top: 8),
                          child: Text('Start date must be before end date.', style: TextStyle(color: Color(0xFFB42318))),
                        ),
                      const SizedBox(height: 18),
                      if (sites.isEmpty)
                        Card(child: _empty('No sites match these filters.', icon: Icons.location_off_outlined))
                      else
                        for (final site in sites)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 10),
                            child: _SiteTile(
                              site: site,
                              canApprove: widget.canApprove,
                              onChanged: _reload,
                              onEdit: () => _editSite(site),
                              onDelete: () => _deleteSite(site),
                            ),
                          ),
                    ],
                  ),
                );
              },
            ),
          ),
        ],
      );
}

class _SiteTile extends StatelessWidget {
  const _SiteTile({
    required this.site,
    required this.canApprove,
    required this.onChanged,
    required this.onEdit,
    required this.onDelete,
  });
  final Site site;
  final bool canApprove;
  final VoidCallback onChanged;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) => Card(
        child: InkWell(
          borderRadius: BorderRadius.circular(18),
          onTap: () async {
            await Navigator.push<void>(context, MaterialPageRoute(builder: (_) => SiteDetailScreen(siteId: site.id, canApprove: canApprove)));
            onChanged();
          },
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: 44,
                  height: 44,
                  decoration: BoxDecoration(color: const Color(0xFFEAF0F5), borderRadius: BorderRadius.circular(14)),
                  child: const Icon(Icons.location_on_outlined, color: _ink),
                ),
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(site.beneficiaryName, style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 15)),
                      const SizedBox(height: 4),
                      Text('${site.projectNo.isEmpty ? site.beneficiaryId : site.projectNo} · ${site.pumpCapacity.isEmpty ? 'Capacity not set' : site.pumpCapacity}', style: const TextStyle(color: _muted, fontSize: 12)),
                      const SizedBox(height: 5),
                      Text([site.city, site.tehsil, site.address].where((part) => part.isNotEmpty).join(', '), maxLines: 2, overflow: TextOverflow.ellipsis, style: const TextStyle(color: _muted, fontSize: 12)),
                      const SizedBox(height: 10),
                      Wrap(
                        spacing: 7,
                        runSpacing: 6,
                        children: [
                          _pill(site.status, color: _statusColor(site.status)),
                          if (site.completionDate != null && site.completionDate!.isNotEmpty)
                            _pill(site.completionDate!, color: const Color(0xFF687989)),
                        ],
                      ),
                    ],
                  ),
                ),
                const Icon(Icons.chevron_right, color: _muted),
                PopupMenuButton<String>(
                  tooltip: 'Site actions',
                  onSelected: (value) => value == 'edit' ? onEdit() : onDelete(),
                  itemBuilder: (_) => const [
                    PopupMenuItem(value: 'edit', child: Text('Edit site')),
                    PopupMenuItem(value: 'delete', child: Text('Delete site')),
                  ],
                ),
              ],
            ),
          ),
        ),
      );
}

class _SiteForm extends StatefulWidget {
  const _SiteForm({this.site});
  final Site? site;

  @override
  State<_SiteForm> createState() => _SiteFormState();
}

class _SiteFormState extends State<_SiteForm> {
  final _key = GlobalKey<FormState>();
  late final TextEditingController _project;
  late final TextEditingController _beneficiaryId;
  late final TextEditingController _name;
  late final TextEditingController _contact;
  late final TextEditingController _city;
  late final TextEditingController _tehsil;
  late final TextEditingController _address;
  late final TextEditingController _date;
  late final TextEditingController _aging;
  late String _capacity;
  static const _capacities = ['3HP', '5HP', '7.5HP', '10HP'];

  @override
  void initState() {
    super.initState();
    final site = widget.site;
    _project = TextEditingController(text: site?.projectNo ?? '');
    _beneficiaryId = TextEditingController(text: site?.beneficiaryId ?? '');
    _name = TextEditingController(text: site?.beneficiaryName ?? '');
    _contact = TextEditingController(text: site?.contactNo ?? '');
    _city = TextEditingController(text: site?.city ?? '');
    _tehsil = TextEditingController(text: site?.tehsil ?? '');
    _address = TextEditingController(text: site?.address ?? '');
    _date = TextEditingController(text: site?.completionDate ?? '');
    _aging = TextEditingController(text: site?.aging?.toString() ?? '');
    _capacity = _capacities.contains(site?.pumpCapacity) ? site!.pumpCapacity : _capacities.first;
  }

  @override
  void dispose() {
    for (final controller in [
      _project,
      _beneficiaryId,
      _name,
      _contact,
      _city,
      _tehsil,
      _address,
      _date,
      _aging,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  String? _required(String? value) =>
      (value ?? '').trim().isEmpty ? 'This field is required' : null;

  void _submit() {
    if (!_key.currentState!.validate()) return;
    Navigator.pop(context, <String, Object?>{
      'projectNo': _project.text.trim(),
      'beneficiaryId': _beneficiaryId.text.trim(),
      'beneficiaryName': _name.text.trim(),
      'contactNo': _contact.text.trim(),
      'city': _city.text.trim(),
      'tehsil': _tehsil.text.trim(),
      'address': _address.text.trim(),
      'completionDate': _date.text.trim().isEmpty ? null : _date.text.trim(),
      'aging': _aging.text.trim().isEmpty ? null : int.parse(_aging.text.trim()),
      'pumpCapacity': _capacity,
    });
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
        title: Text(widget.site == null ? 'Add site' : 'Edit site'),
        content: SizedBox(
          width: 520,
          child: Form(
            key: _key,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextFormField(controller: _project, decoration: const InputDecoration(labelText: 'Project number')),
                  const SizedBox(height: 10),
                  TextFormField(controller: _beneficiaryId, decoration: const InputDecoration(labelText: 'Beneficiary ID'), validator: _required),
                  const SizedBox(height: 10),
                  TextFormField(controller: _name, textCapitalization: TextCapitalization.words, decoration: const InputDecoration(labelText: 'Beneficiary name'), validator: _required),
                  const SizedBox(height: 10),
                  TextFormField(controller: _contact, keyboardType: TextInputType.phone, decoration: const InputDecoration(labelText: 'Contact')),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(child: TextFormField(controller: _city, decoration: const InputDecoration(labelText: 'City'))),
                      const SizedBox(width: 10),
                      Expanded(child: TextFormField(controller: _tehsil, decoration: const InputDecoration(labelText: 'Tehsil'))),
                    ],
                  ),
                  const SizedBox(height: 10),
                  TextFormField(controller: _address, minLines: 2, maxLines: 3, decoration: const InputDecoration(labelText: 'Address')),
                  const SizedBox(height: 10),
                  TextFormField(
                    controller: _date,
                    readOnly: true,
                    decoration: InputDecoration(
                      labelText: 'Completion date',
                      suffixIcon: IconButton(
                        tooltip: 'Choose date',
                        onPressed: () async {
                          final initial = DateTime.tryParse(_date.text) ?? DateTime.now();
                          final picked = await showDatePicker(
                            context: context,
                            initialDate: initial,
                            firstDate: DateTime(2000),
                            lastDate: DateTime(2100),
                          );
                          if (picked != null) {
                            _date.text =
                                '${picked.year.toString().padLeft(4, '0')}-${picked.month.toString().padLeft(2, '0')}-${picked.day.toString().padLeft(2, '0')}';
                          }
                        },
                        icon: const Icon(Icons.calendar_month_outlined),
                      ),
                    ),
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _aging,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(labelText: 'Aging (days)'),
                          validator: (value) {
                            if ((value ?? '').trim().isEmpty) return null;
                            final aging = int.tryParse(value!.trim());
                            return aging == null || aging < 0 ? 'Enter a non-negative number' : null;
                          },
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: DropdownButtonFormField<String>(
                          value: _capacity,
                          decoration: const InputDecoration(labelText: 'Pump capacity'),
                          items: [
                            for (final capacity in _capacities)
                              DropdownMenuItem(value: capacity, child: Text(capacity)),
                          ],
                          onChanged: (value) => setState(() => _capacity = value ?? _capacity),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
          FilledButton(
            onPressed: _submit,
            child: Text(widget.site == null ? 'Create site' : 'Save changes'),
          ),
        ],
      );
}

class SiteDetailScreen extends StatefulWidget {
  const SiteDetailScreen({required this.siteId, required this.canApprove, super.key});
  final String siteId;
  final bool canApprove;

  @override
  State<SiteDetailScreen> createState() => _SiteDetailScreenState();
}

class _SiteDetailScreenState extends State<SiteDetailScreen> {
  late Future<Map<String, Object?>> _future;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _future = Api.siteDetail(widget.siteId);
  }

  void _reload() => setState(() => _future = Api.siteDetail(widget.siteId));

  Future<void> _action(String action, {Map<String, Object?> body = const {}}) async {
    setState(() => _busy = true);
    try {
      await Api.siteAction(widget.siteId, action, body: body);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('${_actionLabel(action)} updated')));
      _reload();
    } catch (error) {
      if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  String _actionLabel(String action) => action[0].toUpperCase() + action.substring(1);

  Future<void> _reject() async {
    final controller = TextEditingController();
    final reason = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Reject completion'),
        content: TextField(
          controller: controller,
          minLines: 2,
          maxLines: 4,
          decoration: const InputDecoration(labelText: 'Reason', hintText: 'Explain what needs to be corrected'),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(context, controller.text.trim()), child: const Text('Reject')),
        ],
      ),
    );
    controller.dispose();
    if (reason == null || reason.trim().isEmpty) return;
    await _action('reject', body: {'reason': reason.trim()});
  }

  Future<void> _complete(Site site) async {
    final initial = DateTime.tryParse(site.completionDate ?? '') ?? DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: initial,
      firstDate: DateTime(2000),
      lastDate: DateTime(2100),
    );
    if (date == null) return;
    final value = '${date.year.toString().padLeft(4, '0')}-${date.month.toString().padLeft(2, '0')}-${date.day.toString().padLeft(2, '0')}';
    await _action('complete', body: {'completionDate': value});
  }

  Future<void> _assign(Site site, List<TeamMember> team) async {
    final result = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (context) => _AssignmentDialog(site: site, team: team),
    );
    if (result != true) return;
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        appBar: AppBar(title: const Text('Site details')),
        body: FutureBuilder<Map<String, Object?>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
            if (!snapshot.hasData) return _loading();
            final site = snapshot.data!['site'] as Site;
            final team = snapshot.data!['team'] as List<TeamMember>;
            final history = snapshot.data!['history'] as List<SiteHistory>;
            return ListView(
              padding: const EdgeInsets.fromLTRB(18, 12, 18, 28),
              children: [
                _pageTitle(context, site.beneficiaryName, 'Project ${site.projectNo.isEmpty ? '—' : site.projectNo} · ${site.beneficiaryId}'),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Wrap(spacing: 8, runSpacing: 8, children: [_pill(site.status, color: _statusColor(site.status)), if (site.pumpCapacity.isNotEmpty) _pill(site.pumpCapacity)]),
                        const SizedBox(height: 16),
                        _DetailLine(icon: Icons.phone_outlined, label: 'Contact', value: site.contactNo),
                        _DetailLine(icon: Icons.location_city_outlined, label: 'Location', value: [site.city, site.tehsil].where((value) => value.isNotEmpty).join(', ')),
                        _DetailLine(icon: Icons.place_outlined, label: 'Address', value: site.address),
                        _DetailLine(icon: Icons.event_outlined, label: 'Completion date', value: site.completionDate ?? ''),
                        _DetailLine(icon: Icons.timelapse_outlined, label: 'Aging', value: site.aging?.toString() ?? ''),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 14),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Assigned team', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
                        const SizedBox(height: 8),
                        if (team.isEmpty) const Text('No team assigned yet.', style: TextStyle(color: _muted)),
                        for (final member in team)
                          ListTile(
                            contentPadding: EdgeInsets.zero,
                            leading: CircleAvatar(backgroundColor: const Color(0xFFEAF0F5), child: Text(member.fullName.isEmpty ? '?' : member.fullName[0].toUpperCase())),
                            title: Text(member.fullName),
                            subtitle: Text('${member.role} · ${member.employeeCode}'),
                            trailing: Text(money(member.earningPaise), style: const TextStyle(fontWeight: FontWeight.bold)),
                          ),
                        const SizedBox(height: 8),
                        if (['UNASSIGNED', 'ASSIGNED', 'CANCELLED', 'COMPLETED'].contains(site.status))
                          SizedBox(
                            width: double.infinity,
                            child: OutlinedButton.icon(
                              onPressed: _busy ? null : () => _assign(site, team),
                              icon: const Icon(Icons.group_add_outlined),
                              label: Text(team.isEmpty ? 'Assign team' : 'Edit assignment'),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 14),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Site actions', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
                        const SizedBox(height: 12),
                        if (site.status == 'ASSIGNED')
                          _ActionButton(label: 'Start work', icon: Icons.play_arrow_rounded, busy: _busy, onPressed: () => _action('start')),
                        if (site.status == 'IN_PROGRESS') ...[
                          _ActionButton(label: 'Mark completed', icon: Icons.check_circle_outline, busy: _busy, onPressed: () => _complete(site)),
                          const SizedBox(height: 8),
                          OutlinedButton.icon(onPressed: _busy ? null : () => _action('block', body: {'reason': 'Blocked by administrator'}), icon: const Icon(Icons.pause_circle_outline), label: const Text('Mark blocked')),
                        ],
                        if (site.status == 'BLOCKED')
                          _ActionButton(label: 'Resume work', icon: Icons.play_circle_outline, busy: _busy, onPressed: () => _action('resume', body: {'reason': 'Resumed by administrator'})),
                        if (site.status == 'COMPLETED' && widget.canApprove) ...[
                          _ActionButton(label: 'Approve completion', icon: Icons.verified_outlined, busy: _busy, onPressed: () => _action('approve')),
                          const SizedBox(height: 8),
                          OutlinedButton.icon(
                            onPressed: _busy ? null : _reject,
                            icon: const Icon(Icons.undo_outlined, color: Color(0xFFB42318)),
                            label: const Text('Reject and request rework'),
                          ),
                        ],
                        if (site.status == 'COMPLETED' && !widget.canApprove)
                          const Text('This site is awaiting an owner’s approval.', style: TextStyle(color: _muted)),
                        if (!['ASSIGNED', 'IN_PROGRESS', 'BLOCKED', 'COMPLETED'].contains(site.status))
                          const Text('There are no workflow actions for the current status.', style: TextStyle(color: _muted)),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 14),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('History', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
                        const SizedBox(height: 6),
                        if (history.isEmpty) const Text('No status changes recorded.', style: TextStyle(color: _muted)),
                        for (final event in history)
                          ListTile(
                            contentPadding: EdgeInsets.zero,
                            leading: const Icon(Icons.history, color: _muted),
                            title: Text(event.to.replaceAll('_', ' ')),
                            subtitle: Text([event.from, event.reason, event.at].where((part) => part.isNotEmpty).join(' · ')),
                          ),
                      ],
                    ),
                  ),
                ),
              ],
            );
          },
        ),
      );
}

class _DetailLine extends StatelessWidget {
  const _DetailLine({required this.icon, required this.label, required this.value});
  final IconData icon;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(icon, size: 19, color: _muted),
            const SizedBox(width: 10),
            SizedBox(width: 112, child: Text(label, style: const TextStyle(color: _muted))),
            Expanded(child: Text(value.isEmpty ? '—' : value)),
          ],
        ),
      );
}

class _ActionButton extends StatelessWidget {
  const _ActionButton({required this.label, required this.icon, required this.busy, required this.onPressed});
  final String label;
  final IconData icon;
  final bool busy;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => SizedBox(
        width: double.infinity,
        child: FilledButton.icon(
          onPressed: busy ? null : onPressed,
          icon: busy ? const SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white)) : Icon(icon),
          label: Text(label),
        ),
      );
}

class _AssignmentDialog extends StatefulWidget {
  const _AssignmentDialog({required this.site, required this.team});
  final Site site;
  final List<TeamMember> team;

  @override
  State<_AssignmentDialog> createState() => _AssignmentDialogState();
}

class _AssignmentDialogState extends State<_AssignmentDialog> {
  List<Employee> _employees = [];
  List<RateCard> _rates = [];
  final List<String?> _installers = [null];
  final List<String?> _helpers = [];
  final List<String> _installerWageInputs = [''];
  final List<String> _helperWageInputs = [];
  String? _rateId;
  bool _loading = true;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final assignedInstallers = widget.team
        .where((member) => member.role.toUpperCase() == 'INSTALLER')
        .map((member) => member.employeeId)
        .toList();
    _installers
      ..clear()
      ..addAll(assignedInstallers.isEmpty ? [null] : assignedInstallers);
    _helpers.addAll(
      widget.team
          .where((member) => member.role.toUpperCase() == 'HELPER')
          .map((member) => member.employeeId),
    );
    _installerWageInputs
      ..clear()
      ..addAll(
        widget.team
            .where((member) => member.role.toUpperCase() == 'INSTALLER')
            .map((member) => (member.earningPaise / 100).toStringAsFixed(2)),
      );
    if (_installerWageInputs.isEmpty) _installerWageInputs.add('');
    _helperWageInputs.addAll(
      widget.team
          .where((member) => member.role.toUpperCase() == 'HELPER')
          .map((member) => (member.earningPaise / 100).toStringAsFixed(2)),
    );
    _load();
  }

  Future<void> _load() async {
    try {
      final results = await Future.wait([Api.listEmployees(), Api.listRateCards()]);
      if (!mounted) return;
      _employees = (results[0] as List<Employee>).where((employee) => employee.isActive).toList();
      _rates = results[1] as List<RateCard>;
      if (_rates.isNotEmpty) {
        final existingVersion = widget.team.firstOrNull?.templateVersionId;
        _rateId = _rates.where((rate) => rate.currentVersionId == existingVersion).firstOrNull?.currentVersionId ?? _rates.first.currentVersionId;
      }
      setState(() => _loading = false);
    } catch (error) {
      if (mounted) setState(() {
        _error = error.toString();
        _loading = false;
      });
    }
  }

  RateCard? get _selectedRate => _rates.where((item) => item.currentVersionId == _rateId).firstOrNull;
  RateRule? get _rule => _selectedRate?.rules.where((item) => item.capacity == widget.site.pumpCapacity).firstOrNull;
  int get _helperTotalPreview {
    final rule = _rule;
    if (rule == null) return 0;
    var total = 0;
    for (var index = 0; index < _helpers.length; index++) {
      total += _parseWage(_helperWageInputs[index]) ?? rule.helperSharePaise;
    }
    return total;
  }

  int get _installerSharePreview {
    final rule = _rule;
    if (rule == null || _installers.isEmpty) return 0;
    return (rule.sitePoolPaise - _helperTotalPreview) ~/ _installers.length;
  }

  Future<void> _save() async {
    final selectedInstallers = _installers.whereType<String>().toList();
    final selectedHelpers = _helpers.whereType<String>().toList();
    if (selectedInstallers.isEmpty || selectedInstallers.length != _installers.length) {
      setState(() => _error = 'Select at least one lead installer.');
      return;
    }
    if (selectedHelpers.length != _helpers.length) {
      setState(() => _error = 'Choose an employee for every helper row or remove that row.');
      return;
    }
    if (_rateId == null || _rule == null) {
      setState(() => _error = 'No rate card has a rule for ${widget.site.pumpCapacity}.');
      return;
    }
    final helperWages = <int>[];
    for (var index = 0; index < selectedHelpers.length; index++) {
      final wage = _parseWage(_helperWageInputs[index]) ?? _rule!.helperSharePaise;
      if (wage < 0) {
        setState(() => _error = 'Enter a valid non-negative wage for each helper.');
        return;
      }
      helperWages.add(wage);
    }
    final helperTotal = helperWages.fold<int>(0, (sum, wage) => sum + wage);
    if (helperTotal > _rule!.sitePoolPaise) {
      setState(() => _error = 'Helper wages cannot exceed the ${money(_rule!.sitePoolPaise)} site pool.');
      return;
    }
    final installerWages = <int>[];
    final installerPool = _rule!.sitePoolPaise - helperTotal;
    final installerBase = installerPool ~/ selectedInstallers.length;
    final installerRemainder = installerPool % selectedInstallers.length;
    for (var index = 0; index < selectedInstallers.length; index++) {
      final defaultWage = installerBase + (index < installerRemainder ? 1 : 0);
      final wage = _parseWage(_installerWageInputs[index]) ?? defaultWage;
      if (wage < 0) {
        setState(() => _error = 'Enter a valid non-negative wage for each lead installer.');
        return;
      }
      installerWages.add(wage);
    }
    final installerTotal = installerWages.fold<int>(0, (sum, wage) => sum + wage);
    if (installerTotal + helperTotal > _rule!.sitePoolPaise) {
      setState(() => _error = 'Worker wages exceed the ${money(_rule!.sitePoolPaise)} site pool.');
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await Api.assignSite(
        widget.site.id,
        rateVersionId: _rateId!,
        installerIds: selectedInstallers,
        helperIds: selectedHelpers,
        installerEarningsPaise: installerWages,
        helperEarningsPaise: helperWages,
      );
      if (mounted) Navigator.pop(context, true);
    } catch (error) {
      if (mounted) setState(() => _error = error.toString());
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  int? _parseWage(String value) {
    if (value.trim().isEmpty) return null;
    final amount = double.tryParse(value.trim());
    if (amount == null || amount < 0 || !amount.isFinite) return -1;
    return (amount * 100).round();
  }

  Widget _personSelect(int index, bool helper) {
    final list = helper ? _helpers : _installers;
    final value = list[index];
    final sameRole = list.whereType<String>().toSet();
    return Row(
      children: [
        Expanded(
          flex: 3,
          child: DropdownButtonFormField<String>(
            value: value,
            decoration: InputDecoration(
              labelText: helper ? 'Helper ${index + 1}' : 'Lead installer ${index + 1}',
            ),
            items: [
              const DropdownMenuItem(value: null, child: Text('Select employee')),
              for (final employee in _employees)
                DropdownMenuItem(
                  value: employee.id,
                  enabled: !sameRole.contains(employee.id) || employee.id == value,
                  child: Text('${employee.fullName} · ${employee.workerRole}', overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (id) => setState(() => list[index] = id),
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          flex: 2,
          child: TextFormField(
            key: ValueKey('$helper-$index-${value ?? 'empty'}'),
            initialValue: helper ? _helperWageInputs[index] : _installerWageInputs[index],
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            decoration: InputDecoration(
              labelText: '₹ ${helper ? 'helper' : 'lead'}',
              hintText: helper
                  ? _rule == null
                      ? '0.00'
                      : (_rule!.helperSharePaise / 100).toStringAsFixed(2)
                  : _rule == null
                      ? '0.00'
                      : (_installerSharePreview / 100).toStringAsFixed(2),
            ),
            onChanged: (text) => setState(
              () => (helper ? _helperWageInputs : _installerWageInputs)[index] = text,
            ),
            validator: (text) {
              if ((text ?? '').trim().isEmpty) return null;
              final amount = double.tryParse(text!);
              return amount == null || amount < 0 ? 'Invalid' : null;
            },
          ),
        ),
        if (helper || list.length > 1)
          IconButton(
            tooltip: 'Remove row',
            onPressed: () => setState(() {
              list.removeAt(index);
              (helper ? _helperWageInputs : _installerWageInputs).removeAt(index);
            }),
            icon: const Icon(Icons.remove_circle_outline, color: Color(0xFFB42318)),
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
        title: Text(widget.team.isEmpty ? 'Assign site team' : 'Edit site team'),
        content: SizedBox(
          width: 540,
          child: _loading
              ? const SizedBox(height: 120, child: Center(child: CircularProgressIndicator()))
              : Form(
                  child: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (_error != null)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 12),
                            child: InlineError(message: _error!),
                          ),
                        if (_employees.isEmpty)
                          const InlineError(
                            message: 'No active employees are available. Add or activate employees before assigning a site.',
                          ),
                        DropdownButtonFormField<String>(
                          value: _rateId,
                          decoration: const InputDecoration(labelText: 'Rate card'),
                          items: [
                            for (final rate in _rates)
                              DropdownMenuItem(
                                value: rate.currentVersionId,
                                child: Text('${rate.name} · v${rate.version}'),
                              ),
                          ],
                          onChanged: (value) => setState(() => _rateId = value),
                        ),
                        const SizedBox(height: 16),
                        Row(
                          children: [
                            const Expanded(
                              child: Text('Lead installers', style: TextStyle(fontWeight: FontWeight.bold)),
                            ),
                            TextButton.icon(
                              onPressed: () => setState(() {
                                _installers.add(null);
                                _installerWageInputs.add('');
                              }),
                              icon: const Icon(Icons.add),
                              label: const Text('Add lead'),
                            ),
                          ],
                        ),
                        for (var index = 0; index < _installers.length; index++)
                          _personSelect(index, false),
                        const SizedBox(height: 10),
                        Row(
                          children: [
                            const Expanded(
                              child: Text('Helpers', style: TextStyle(fontWeight: FontWeight.bold)),
                            ),
                            TextButton.icon(
                              onPressed: () => setState(() {
                                _helpers.add(null);
                                _helperWageInputs.add('');
                              }),
                              icon: const Icon(Icons.add),
                              label: const Text('Add helper'),
                            ),
                          ],
                        ),
                        for (var index = 0; index < _helpers.length; index++)
                          _personSelect(index, true),
                        if (_rule != null) ...[
                          const SizedBox(height: 14),
                          Container(
                            padding: const EdgeInsets.all(12),
                            decoration: BoxDecoration(
                              color: const Color(0xFFF0F5F8),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: Text(
                              'Pool ${money(_rule!.sitePoolPaise)} · default helper ${money(_rule!.helperSharePaise)}. Leave a wage blank to use the rate-card default.',
                            ),
                          ),
                        ],
                        if (widget.site.status == 'COMPLETED')
                          const Padding(
                            padding: EdgeInsets.only(top: 12),
                            child: Text(
                              'Saving a new assignment returns this site to Assigned; it must be completed again before approval.',
                              style: TextStyle(color: _muted),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: _loading || _saving || _employees.isEmpty ? null : _save,
            child: Text(_saving ? 'Saving…' : 'Save assignment'),
          ),
        ],
      );
}

class EmployeesScreen extends StatefulWidget {
    const EmployeesScreen({super.key});
    @override
    State<EmployeesScreen> createState() => _EmployeesScreenState();
  }

  class _EmployeesScreenState extends State<EmployeesScreen> {
    final _search = TextEditingController();
    String _query = '';
    late Future<List<Employee>> _future;

    @override
    void initState() {
      super.initState();
      _future = Api.listEmployees();
    }

    @override
    void dispose() {
      _search.dispose();
      super.dispose();
    }

    void _reload() => setState(() => _future = Api.listEmployees());

    Future<void> _edit([Employee? employee]) async {
      final result = await showDialog<Map<String, Object?>>(
        context: context,
        builder: (_) => _EmployeeForm(employee: employee),
      );
      if (result == null) return;
      try {
        await Api.saveEmployee(result, id: employee?.id);
        if (!mounted) return;
        _reload();
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(employee == null ? 'Employee added' : 'Employee updated')));
      } catch (error) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
      }
    }

    Future<void> _delete(Employee employee) async {
      final confirmed = await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          title: const Text('Delete employee?'),
          content: Text('Delete ${employee.fullName}? Employees referenced by work or payments may not be removable.'),
          actions: [
            TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
            FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Delete')),
          ],
        ),
      );
      if (confirmed != true) return;
      try {
        await Api.deleteEmployee(employee.id);
        if (mounted) _reload();
      } catch (error) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
      }
    }

    @override
    Widget build(BuildContext context) => FutureBuilder<List<Employee>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
            if (!snapshot.hasData) return _loading();
            final all = snapshot.data!;
            final employees = all.where((employee) {
              final text = '${employee.fullName} ${employee.employeeCode} ${employee.mobile} ${employee.workerRole}'.toLowerCase();
              return text.contains(_query.toLowerCase());
            }).toList();
            return RefreshIndicator(
              onRefresh: () async => _reload(),
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
                children: [
                  Row(
                    children: [
                      Expanded(child: _pageTitle(context, 'Employees', 'Manage the workforce directory')),
                      IconButton.filledTonal(tooltip: 'Add employee', onPressed: () => _edit(), icon: const Icon(Icons.person_add_alt_1_outlined)),
                    ],
                  ),
                  TextField(
                    controller: _search,
                    onChanged: (value) => setState(() => _query = value),
                    decoration: const InputDecoration(hintText: 'Search name, code, mobile or role', prefixIcon: Icon(Icons.search)),
                  ),
                  const SizedBox(height: 14),
                  if (employees.isEmpty)
                    Card(child: _empty('No employees match your search.', icon: Icons.groups_outlined))
                  else
                    for (final employee in employees)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 10),
                        child: Card(
                          child: Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
                            child: ListTile(
                              contentPadding: EdgeInsets.zero,
                              leading: CircleAvatar(
                                backgroundColor: const Color(0xFFEAF0F5),
                                child: Text(employee.fullName.isEmpty ? '?' : employee.fullName[0].toUpperCase(), style: const TextStyle(color: _ink, fontWeight: FontWeight.bold)),
                              ),
                              title: Text(employee.fullName, style: const TextStyle(fontWeight: FontWeight.w700)),
                              subtitle: Text('${employee.employeeCode} · ${employee.mobile}\n${employee.workerRole}${employee.isActive ? '' : ' · inactive'}'),
                              isThreeLine: true,
                              trailing: PopupMenuButton<String>(
                                onSelected: (value) => value == 'edit' ? _edit(employee) : _delete(employee),
                                itemBuilder: (_) => const [
                                  PopupMenuItem(value: 'edit', child: Text('Edit')),
                                  PopupMenuItem(value: 'delete', child: Text('Delete')),
                                ],
                              ),
                            ),
                          ),
                        ),
                      ),
                ],
              ),
            );
          },
        );
  }

  class _EmployeeForm extends StatefulWidget {
    const _EmployeeForm({this.employee});
    final Employee? employee;
    @override
    State<_EmployeeForm> createState() => _EmployeeFormState();
  }

  class _EmployeeFormState extends State<_EmployeeForm> {
    final _key = GlobalKey<FormState>();
    late final TextEditingController _code;
    late final TextEditingController _name;
    late final TextEditingController _mobile;
    late String _role;

    @override
    void initState() {
      super.initState();
      _code = TextEditingController(text: widget.employee?.employeeCode ?? '');
      _name = TextEditingController(text: widget.employee?.fullName ?? '');
      _mobile = TextEditingController(text: widget.employee?.mobile ?? '');
      _role = widget.employee?.workerRole ?? 'helper';
    }

    @override
    void dispose() {
      _code.dispose();
      _name.dispose();
      _mobile.dispose();
      super.dispose();
    }

    void _submit() {
      if (!_key.currentState!.validate()) return;
      Navigator.pop(context, <String, Object?>{
        'employeeCode': _code.text.trim(),
        'fullName': _name.text.trim(),
        'mobile': _mobile.text.trim(),
        'workerRole': _role,
      });
    }

    @override
    Widget build(BuildContext context) => AlertDialog(
          title: Text(widget.employee == null ? 'Add employee' : 'Edit employee'),
          content: SizedBox(
            width: 440,
            child: Form(
              key: _key,
              child: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TextFormField(controller: _code, decoration: const InputDecoration(labelText: 'Employee code'), validator: _required),
                    const SizedBox(height: 12),
                    TextFormField(controller: _name, textCapitalization: TextCapitalization.words, decoration: const InputDecoration(labelText: 'Full name'), validator: _required),
                    const SizedBox(height: 12),
                    TextFormField(controller: _mobile, keyboardType: TextInputType.phone, decoration: const InputDecoration(labelText: 'Mobile number'), validator: _required),
                    const SizedBox(height: 12),
                    DropdownButtonFormField<String>(
                      value: _role,
                      decoration: const InputDecoration(labelText: 'Role'),
                      items: const [
                        DropdownMenuItem(value: 'installer', child: Text('Installer')),
                        DropdownMenuItem(value: 'helper', child: Text('Helper')),
                        DropdownMenuItem(value: 'office', child: Text('Office')),
                      ],
                      onChanged: (value) => setState(() => _role = value ?? _role),
                    ),
                    if (widget.employee == null)
                      const Padding(
                        padding: EdgeInsets.only(top: 12),
                        child: Text('New employee accounts start with ChangeMe@123, matching the current API default.', style: TextStyle(color: _muted)),
                      ),
                  ],
                ),
              ),
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
            FilledButton(onPressed: _submit, child: Text(widget.employee == null ? 'Create employee' : 'Save changes')),
          ],
        );

    String? _required(String? value) => (value ?? '').trim().isEmpty ? 'This field is required' : null;
  }

  class RateCardsScreen extends StatefulWidget {
    const RateCardsScreen({super.key});
    @override
    State<RateCardsScreen> createState() => _RateCardsScreenState();
  }

  class _RateCardsScreenState extends State<RateCardsScreen> {
    late Future<List<RateCard>> _future;

    @override
    void initState() {
      super.initState();
      _future = Api.listRateCards();
    }

    void _reload() => setState(() => _future = Api.listRateCards());

    Future<void> _edit([RateCard? card]) async {
      final result = await showDialog<_RateInput>(
        context: context,
        builder: (_) => _RateForm(card: card),
      );
      if (result == null) return;
      try {
        await Api.saveRateCard(result.name, result.rules, id: card?.id);
        if (mounted) {
          _reload();
          ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(card == null ? 'Rate card created' : 'Rate card updated. Existing assignments keep their version.')));
        }
      } catch (error) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
      }
    }

    Future<void> _delete(RateCard card) async {
      final confirmed = await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          title: const Text('Delete rate card?'),
          content: Text('Delete "${card.name}"? Cards referenced by assignments cannot be deleted.'),
          actions: [
            TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
            FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Delete')),
          ],
        ),
      );
      if (confirmed != true) return;
      try {
        await Api.deleteRateCard(card.id);
        if (mounted) _reload();
      } catch (error) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
      }
    }

    @override
    Widget build(BuildContext context) => FutureBuilder<List<RateCard>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
            if (!snapshot.hasData) return _loading();
            final cards = snapshot.data!;
            return RefreshIndicator(
              onRefresh: () async => _reload(),
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
                children: [
                  Row(
                    children: [
                      Expanded(child: _pageTitle(context, 'Rate cards', 'Versioned rates used for team assignments')),
                      IconButton.filledTonal(tooltip: 'Add rate card', onPressed: () => _edit(), icon: const Icon(Icons.add)),
                    ],
                  ),
                  if (cards.isEmpty)
                    Card(child: _empty('No rate cards are configured.', icon: Icons.price_change_outlined))
                  else
                    for (final card in cards)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 12),
                        child: Card(
                          child: Padding(
                            padding: const EdgeInsets.all(16),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Row(
                                  children: [
                                    Expanded(child: Text(card.name, style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 16))),
                                    _pill('v${card.version}', color: const Color(0xFF2473A6)),
                                    PopupMenuButton<String>(
                                      onSelected: (value) => value == 'edit' ? _edit(card) : _delete(card),
                                      itemBuilder: (_) => const [
                                        PopupMenuItem(value: 'edit', child: Text('Edit')),
                                        PopupMenuItem(value: 'delete', child: Text('Delete')),
                                      ],
                                    ),
                                  ],
                                ),
                                const SizedBox(height: 8),
                                for (final rule in card.rules)
                                  Padding(
                                    padding: const EdgeInsets.symmetric(vertical: 5),
                                    child: Row(
                                      children: [
                                        Expanded(child: Text(rule.capacity, style: const TextStyle(fontWeight: FontWeight.w600))),
                                        Text('${money(rule.sitePoolPaise)} pool · ${money(rule.helperSharePaise)} / helper', style: const TextStyle(color: _muted, fontSize: 12)),
                                      ],
                                    ),
                                  ),
                              ],
                            ),
                          ),
                        ),
                      ),
                ],
              ),
            );
          },
        );
  }

  class _RateInput {
    const _RateInput(this.name, this.rules);
    final String name;
    final List<RateRule> rules;
  }

  class _RateForm extends StatefulWidget {
    const _RateForm({this.card});
    final RateCard? card;
    @override
    State<_RateForm> createState() => _RateFormState();
  }

  class _RateFormState extends State<_RateForm> {
    final _key = GlobalKey<FormState>();
    late final TextEditingController _name;
    late final List<TextEditingController> _pools;
    late final List<TextEditingController> _helpers;
    static const _capacities = ['3HP', '5HP', '7.5HP', '10HP'];
    static const _defaultPools = [230000, 280000, 330000, 380000];
    static const _defaultHelpers = [50000, 65000, 80000, 95000];

    @override
    void initState() {
      super.initState();
      _name = TextEditingController(text: widget.card?.name ?? '');
      _pools = List.generate(_capacities.length, (index) {
        final rule = widget.card?.rules.where((item) => item.capacity == _capacities[index]).firstOrNull;
        return TextEditingController(text: ((rule?.sitePoolPaise ?? _defaultPools[index]) / 100).toStringAsFixed(0));
      });
      _helpers = List.generate(_capacities.length, (index) {
        final rule = widget.card?.rules.where((item) => item.capacity == _capacities[index]).firstOrNull;
        return TextEditingController(text: ((rule?.helperSharePaise ?? _defaultHelpers[index]) / 100).toStringAsFixed(0));
      });
    }

    @override
    void dispose() {
      _name.dispose();
      for (final item in [..._pools, ..._helpers]) {
        item.dispose();
      }
      super.dispose();
    }

    void _submit() {
      if (!_key.currentState!.validate()) return;
      final rules = <RateRule>[];
      for (var index = 0; index < _capacities.length; index++) {
        final pool = (double.tryParse(_pools[index].text) ?? 0) * 100;
        final helper = (double.tryParse(_helpers[index].text) ?? 0) * 100;
        if (helper > pool) {
          ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('${_capacities[index]} helper share cannot exceed the site pool.')));
          return;
        }
        rules.add(RateRule(capacity: _capacities[index], sitePoolPaise: pool.round(), helperSharePaise: helper.round()));
      }
      Navigator.pop(context, _RateInput(_name.text.trim(), rules));
    }

    String? _amount(String? value) {
      final amount = double.tryParse(value ?? '');
      return amount == null || amount < 0 ? 'Enter a valid non-negative amount' : null;
    }

    @override
    Widget build(BuildContext context) => AlertDialog(
          title: Text(widget.card == null ? 'Add rate card' : 'Edit rate card'),
          content: SizedBox(
            width: 520,
            child: Form(
              key: _key,
              child: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TextFormField(controller: _name, decoration: const InputDecoration(labelText: 'Rate card name'), validator: (value) => (value ?? '').trim().isEmpty ? 'Enter a name' : null),
                    const SizedBox(height: 16),
                    for (var index = 0; index < _capacities.length; index++)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 12),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(_capacities[index], style: const TextStyle(fontWeight: FontWeight.bold)),
                            const SizedBox(height: 6),
                            Row(
                              children: [
                                Expanded(child: TextFormField(controller: _pools[index], keyboardType: TextInputType.number, decoration: const InputDecoration(labelText: 'Site pool (₹)'), validator: _amount)),
                                const SizedBox(width: 10),
                                Expanded(child: TextFormField(controller: _helpers[index], keyboardType: TextInputType.number, decoration: const InputDecoration(labelText: 'Helper share (₹)'), validator: _amount)),
                              ],
                            ),
                          ],
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
            FilledButton(onPressed: _submit, child: Text(widget.card == null ? 'Create card' : 'Save new version')),
          ],
        );
  }

  class PaymentsScreen extends StatefulWidget {
        const PaymentsScreen({super.key});
        @override
        State<PaymentsScreen> createState() => _PaymentsScreenState();
  }

  class _PaymentsScreenState extends State<PaymentsScreen> {
        final _search = TextEditingController();
        Timer? _searchTimer;
        String _query = '';
        late Future<List<Payment>> _future;

        @override
        void initState() {
          super.initState();
          _future = Api.listPayments();
        }

        @override
        void dispose() {
          _searchTimer?.cancel();
          _search.dispose();
          super.dispose();
        }

        void _reload() => setState(() => _future = Api.listPayments(search: _query));

        Future<void> _edit([Payment? payment]) async {
          final result = await showDialog<Map<String, Object?>>(
            context: context,
            builder: (_) => _PaymentForm(payment: payment),
          );
          if (result == null) return;
          try {
            await Api.savePayment(result, id: payment?.id);
            if (mounted) {
              _reload();
              ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(payment == null ? 'Payment recorded' : 'Payment updated')));
            }
          } catch (error) {
            if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
          }
        }

        Future<void> _delete(Payment payment) async {
          final confirmed = await showDialog<bool>(
            context: context,
            builder: (context) => AlertDialog(
              title: const Text('Delete payment?'),
              content: Text('Delete ${money(payment.amountPaise)} paid to ${payment.fullName}? This also updates the linked ledger entry.'),
              actions: [
                TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
                FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Delete')),
              ],
            ),
          );
          if (confirmed != true) return;
          try {
            await Api.deletePayment(payment.id);
            if (mounted) _reload();
          } catch (error) {
            if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(error.toString())));
          }
        }

        @override
        Widget build(BuildContext context) => FutureBuilder<List<Payment>>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
                if (!snapshot.hasData) return _loading();
                final payments = snapshot.data!;
                return RefreshIndicator(
                  onRefresh: () async => _reload(),
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
                    children: [
                      Row(
                        children: [
                          Expanded(child: _pageTitle(context, 'Payments', 'Record and reconcile employee payments')),
                          IconButton.filledTonal(tooltip: 'Add payment', onPressed: () => _edit(), icon: const Icon(Icons.add_card_outlined)),
                        ],
                      ),
                      TextField(
                        controller: _search,
                        onChanged: (value) {
                          _query = value;
                          _searchTimer?.cancel();
                          _searchTimer = Timer(const Duration(milliseconds: 300), _reload);
                        },
                        decoration: const InputDecoration(hintText: 'Search employee, method or reference', prefixIcon: Icon(Icons.search)),
                      ),
                      const SizedBox(height: 14),
                      if (payments.isEmpty)
                        Card(child: _empty('No payments found.', icon: Icons.payments_outlined))
                      else
                        for (final payment in payments)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 10),
                            child: Card(
                              child: ListTile(
                                contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
                                leading: CircleAvatar(
                                  backgroundColor: const Color(0xFFE9F4EF),
                                  child: const Icon(Icons.currency_rupee, color: _green),
                                ),
                                title: Text(payment.fullName, style: const TextStyle(fontWeight: FontWeight.w700)),
                                subtitle: Text('${payment.description}\n${_formatDate(payment.occurredAt)} · ${payment.method}${payment.reference.isEmpty ? '' : ' · ${payment.reference}'}'),
                                isThreeLine: true,
                                trailing: SizedBox(
                                  width: 112,
                                  child: Column(
                                    mainAxisAlignment: MainAxisAlignment.center,
                                    crossAxisAlignment: CrossAxisAlignment.end,
                                    children: [
                                      Text(money(payment.amountPaise), maxLines: 1, style: const TextStyle(fontWeight: FontWeight.bold)),
                                      PopupMenuButton<String>(
                                        padding: EdgeInsets.zero,
                                        onSelected: (value) => value == 'edit' ? _edit(payment) : _delete(payment),
                                        itemBuilder: (_) => const [
                                          PopupMenuItem(value: 'edit', child: Text('Edit')),
                                          PopupMenuItem(value: 'delete', child: Text('Delete')),
                                        ],
                                      ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                          ),
                    ],
                  ),
                );
              },
            );
  }
}

  class FinanceScreen extends StatefulWidget {
    const FinanceScreen({super.key});
    @override
    State<FinanceScreen> createState() => _FinanceScreenState();
  }

  class _FinanceScreenState extends State<FinanceScreen> {
    int _tab = 0;

    @override
    Widget build(BuildContext context) => Column(
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 12, 20, 0),
              child: SegmentedButton<int>(
                segments: const [
                  ButtonSegment(value: 0, icon: Icon(Icons.payments_outlined), label: Text('Payments')),
                  ButtonSegment(value: 1, icon: Icon(Icons.bar_chart_outlined), label: Text('Reports')),
                ],
                selected: {_tab},
                onSelectionChanged: (selection) => setState(() => _tab = selection.first),
              ),
            ),
            Expanded(
              child: IndexedStack(
                index: _tab,
                children: const [PaymentsScreen(), ReportsScreen()],
              ),
            ),
          ],
        );
  }

  String _formatDate(String value) {
        if (value.isEmpty) return 'Date not set';
        final date = DateTime.tryParse(value);
        if (date == null) return value;
        return '${date.day.toString().padLeft(2, '0')}/${date.month.toString().padLeft(2, '0')}/${date.year}';
  }

  class _PaymentForm extends StatefulWidget {
        const _PaymentForm({this.payment});
        final Payment? payment;
        @override
        State<_PaymentForm> createState() => _PaymentFormState();
  }

  class _PaymentFormState extends State<_PaymentForm> {
        final _key = GlobalKey<FormState>();
        late final TextEditingController _amount;
        late final TextEditingController _description;
        late final TextEditingController _reference;
        late final TextEditingController _date;
        late String? _employeeId;
        late String _method;
        List<Employee> _employees = [];
        bool _loading = true;
        String? _loadError;

        static const _methods = ['CASH', 'UPI', 'BANK_TRANSFER', 'CHEQUE', 'OTHER'];

        @override
        void initState() {
          super.initState();
          final payment = widget.payment;
          _amount = TextEditingController(text: payment == null ? '' : (payment.amountPaise / 100).toStringAsFixed(2));
          _description = TextEditingController(text: payment?.description ?? '');
          _reference = TextEditingController(text: payment?.reference ?? '');
          _date = TextEditingController(text: payment == null || payment.occurredAt.isEmpty ? _today() : payment.occurredAt.substring(0, 10));
          _employeeId = payment?.employeeId;
          _method = payment?.method ?? 'CASH';
          _loadEmployees();
        }

        String _today() {
          final now = DateTime.now();
          return '${now.year.toString().padLeft(4, '0')}-${now.month.toString().padLeft(2, '0')}-${now.day.toString().padLeft(2, '0')}';
        }

        Future<void> _loadEmployees() async {
          try {
            final employees = await Api.listEmployees();
            if (!mounted) return;
            setState(() {
              _employees = employees;
              _employeeId ??= _employees.firstOrNull?.id;
              _loading = false;
            });
          } catch (error) {
            if (mounted) setState(() {
              _loadError = error.toString();
              _loading = false;
            });
          }
        }

        @override
        void dispose() {
          _amount.dispose();
          _description.dispose();
          _reference.dispose();
          _date.dispose();
          super.dispose();
        }

        void _submit() {
          if (!_key.currentState!.validate()) return;
          final amount = double.parse(_amount.text) * 100;
          Navigator.pop(context, <String, Object?>{
            'employeeId': _employeeId,
            'amountPaise': amount.round(),
            'method': _method,
            'description': _description.text.trim(),
            'reference': _reference.text.trim(),
            'occurredAt': _date.text.trim(),
          });
        }

        @override
        Widget build(BuildContext context) => AlertDialog(
              title: Text(widget.payment == null ? 'Record payment' : 'Edit payment'),
              content: SizedBox(
                width: 480,
                child: _loading
                    ? const SizedBox(height: 140, child: Center(child: CircularProgressIndicator()))
                    : Form(
                        key: _key,
                        child: SingleChildScrollView(
                          child: Column(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              if (_loadError != null) InlineError(message: _loadError!),
                              if (_employees.isEmpty && _loadError == null) const InlineError(message: 'Add an active employee before recording a payment.'),
                              DropdownButtonFormField<String>(
                                value: _employeeId,
                                decoration: const InputDecoration(labelText: 'Employee'),
                                items: [
                                  for (final employee in _employees)
                                    DropdownMenuItem(value: employee.id, child: Text('${employee.fullName} · ${employee.employeeCode}', overflow: TextOverflow.ellipsis)),
                                ],
                                validator: (value) => value == null ? 'Select an employee' : null,
                                onChanged: (value) => setState(() => _employeeId = value),
                              ),
                              const SizedBox(height: 12),
                              TextFormField(
                                controller: _amount,
                                keyboardType: const TextInputType.numberWithOptions(decimal: true),
                                decoration: const InputDecoration(labelText: 'Amount (₹)'),
                                validator: (value) {
                                  final amount = double.tryParse(value ?? '');
                                  return amount == null || amount <= 0 ? 'Enter an amount greater than zero' : null;
                                },
                              ),
                              const SizedBox(height: 12),
                              DropdownButtonFormField<String>(
                                value: _method,
                                decoration: const InputDecoration(labelText: 'Payment method'),
                                items: [for (final method in _methods) DropdownMenuItem(value: method, child: Text(method.replaceAll('_', ' ')))],
                                onChanged: (value) => setState(() => _method = value ?? _method),
                              ),
                              const SizedBox(height: 12),
                              TextFormField(
                                controller: _date,
                                decoration: const InputDecoration(labelText: 'Payment date', hintText: 'YYYY-MM-DD'),
                                validator: (value) => DateTime.tryParse(value ?? '') == null ? 'Enter a valid date' : null,
                              ),
                              const SizedBox(height: 12),
                              TextFormField(controller: _description, decoration: const InputDecoration(labelText: 'Description'), validator: (value) => (value ?? '').trim().isEmpty ? 'Enter a description' : null),
                              const SizedBox(height: 12),
                              TextFormField(controller: _reference, decoration: const InputDecoration(labelText: 'Reference (optional)')),
                            ],
                          ),
                        ),
                      ),
              ),
              actions: [
                TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
                FilledButton(
                  onPressed: _loading || _employees.isEmpty ? null : _submit,
                  child: Text(widget.payment == null ? 'Record payment' : 'Save changes'),
                ),
              ],
            );
  }

  class ReportsScreen extends StatefulWidget {
        const ReportsScreen({super.key});
        @override
        State<ReportsScreen> createState() => _ReportsScreenState();
  }

  class _ReportsScreenState extends State<ReportsScreen> {
        late Future<List<EarningsRow>> _future;

        @override
        void initState() {
          super.initState();
          _future = Api.reportEarnings();
        }

        void _reload() => setState(() => _future = Api.reportEarnings());

        @override
        Widget build(BuildContext context) => FutureBuilder<List<EarningsRow>>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.hasError) return _errorState(snapshot.error.toString(), _reload);
                if (!snapshot.hasData) return _loading();
                final rows = snapshot.data!;
                final earned = rows.fold<int>(0, (sum, row) => sum + row.earnedPaise);
                final paid = rows.fold<int>(0, (sum, row) => sum + row.paidPaise.abs());
                final balance = rows.fold<int>(0, (sum, row) => sum + row.balancePaise);
                return RefreshIndicator(
                  onRefresh: () async => _reload(),
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
                    children: [
                      _pageTitle(context, 'Reports', 'Approved earnings against payments'),
                      LayoutBuilder(
                        builder: (context, constraints) {
                          final maxWidth = (constraints.maxWidth - 20) / 3;
                          return Wrap(
                            spacing: 10,
                            runSpacing: 10,
                            children: [
                              _MoneyCard(label: 'Earned', amount: earned, width: maxWidth, color: _green),
                              _MoneyCard(label: 'Paid', amount: paid, width: maxWidth, color: _ink),
                              _MoneyCard(label: 'Outstanding', amount: balance, width: maxWidth, color: const Color(0xFFB45309)),
                            ],
                          );
                        },
                      ),
                      const SizedBox(height: 18),
                      Card(
                        child: Column(
                          children: [
                            Padding(
                              padding: const EdgeInsets.fromLTRB(16, 16, 16, 8),
                              child: Row(
                                children: [
                                  Expanded(child: Text('Employee earnings', style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold))),
                                  Text('${rows.length} people', style: const TextStyle(color: _muted, fontSize: 12)),
                                ],
                              ),
                            ),
                            if (rows.isEmpty)
                              _empty('No approved earnings yet.')
                            else
                              for (final row in rows)
                                ListTile(
                                  title: Text(row.fullName, style: const TextStyle(fontWeight: FontWeight.w700)),
                                  subtitle: Text('${row.employeeCode} · Earned ${money(row.earnedPaise)} · Paid ${money(row.paidPaise.abs())}'),
                                  trailing: Text(money(row.balancePaise), style: const TextStyle(fontWeight: FontWeight.bold, color: _ink)),
                                ),
                          ],
                        ),
                      ),
                    ],
                  ),
                );
              },
            );
  }

  class _MoneyCard extends StatelessWidget {
        const _MoneyCard({required this.label, required this.amount, required this.width, required this.color});
        final String label;
        final int amount;
        final double width;
        final Color color;

        @override
        Widget build(BuildContext context) => SizedBox(
              width: width,
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(label, style: const TextStyle(color: _muted, fontSize: 12)),
                      const SizedBox(height: 6),
                      FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(money(amount), style: TextStyle(color: color, fontWeight: FontWeight.w800, fontSize: 20))),
                    ],
                  ),
                ),
              ),
            );
  }

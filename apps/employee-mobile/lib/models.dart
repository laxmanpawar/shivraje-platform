int _intValue(Object? value) => value is num ? value.toInt() : int.tryParse('$value') ?? 0;
String _stringValue(Object? value) => value?.toString() ?? '';

class AdminUser {
  const AdminUser({
    required this.id,
    required this.fullName,
    required this.role,
    required this.employeeCode,
  });

  final String id;
  final String fullName;
  final String role;
  final String employeeCode;

  factory AdminUser.fromJson(Map<String, dynamic> json) => AdminUser(
        id: _stringValue(json['id']),
        fullName: _stringValue(json['fullName']),
        role: _stringValue(json['role']).toLowerCase(),
        employeeCode: _stringValue(json['employeeCode']),
      );
}

class Site {
  const Site({
    required this.id,
    required this.beneficiaryId,
    required this.beneficiaryName,
    required this.status,
    this.projectNo = '',
    this.contactNo = '',
    this.city = '',
    this.tehsil = '',
    this.address = '',
    this.completionDate,
    this.aging,
    this.pumpCapacity = '',
  });

  final String id;
  final String projectNo;
  final String beneficiaryId;
  final String beneficiaryName;
  final String contactNo;
  final String city;
  final String tehsil;
  final String address;
  final String? completionDate;
  final int? aging;
  final String pumpCapacity;
  final String status;

  factory Site.fromJson(Map<String, dynamic> json) => Site(
        id: _stringValue(json['id']),
        projectNo: _stringValue(json['projectNo']),
        beneficiaryId: _stringValue(json['beneficiaryId']),
        beneficiaryName: _stringValue(json['beneficiaryName']),
        contactNo: _stringValue(json['contactNo']),
        city: _stringValue(json['city']),
        tehsil: _stringValue(json['tehsil']),
        address: _stringValue(json['address']),
        completionDate: json['completionDate']?.toString(),
        aging: json['aging'] == null ? null : _intValue(json['aging']),
        pumpCapacity: _stringValue(json['pumpCapacity']),
        status: _stringValue(json['status']),
      );
}

class TeamMember {
  const TeamMember({
    required this.employeeId,
    required this.fullName,
    required this.employeeCode,
    required this.role,
    required this.earningPaise,
    this.templateVersionId = '',
  });

  final String employeeId;
  final String fullName;
  final String employeeCode;
  final String role;
  final int earningPaise;
  final String templateVersionId;

  factory TeamMember.fromJson(Map<String, dynamic> json) => TeamMember(
        employeeId: _stringValue(json['employeeId']),
        fullName: _stringValue(json['fullName']),
        employeeCode: _stringValue(json['employeeCode']),
        role: _stringValue(json['role']),
        earningPaise: _intValue(json['earningPaise']),
        templateVersionId: _stringValue(json['templateVersionId']),
      );
}

class SiteHistory {
  const SiteHistory({required this.to, required this.at, this.from = '', this.reason = ''});

  final String from;
  final String to;
  final String reason;
  final String at;

  factory SiteHistory.fromJson(Map<String, dynamic> json) => SiteHistory(
        from: _stringValue(json['from']),
        to: _stringValue(json['to']),
        reason: _stringValue(json['reason']),
        at: _stringValue(json['at']),
      );
}

class Employee {
  const Employee({
    required this.id,
    required this.employeeCode,
    required this.fullName,
    required this.mobile,
    required this.workerRole,
    this.isActive = true,
  });

  final String id;
  final String employeeCode;
  final String fullName;
  final String mobile;
  final String workerRole;
  final bool isActive;

  factory Employee.fromJson(Map<String, dynamic> json) => Employee(
        id: _stringValue(json['id']),
        employeeCode: _stringValue(json['employeeCode']),
        fullName: _stringValue(json['fullName']),
        mobile: _stringValue(json['mobile']),
        workerRole: _stringValue(json['workerRole']),
        isActive: json['isActive'] != false,
      );
}

class RateRule {
  const RateRule({required this.capacity, required this.sitePoolPaise, required this.helperSharePaise});

  final String capacity;
  final int sitePoolPaise;
  final int helperSharePaise;

  factory RateRule.fromJson(Map<String, dynamic> json) => RateRule(
        capacity: _stringValue(json['capacity']),
        sitePoolPaise: _intValue(json['sitePoolPaise']),
        helperSharePaise: _intValue(json['helperSharePaise']),
      );

  Map<String, Object> toJson() => {
        'capacity': capacity,
        'sitePoolPaise': sitePoolPaise,
        'helperSharePaise': helperSharePaise,
      };
}

class RateCard {
  const RateCard({
    required this.id,
    required this.name,
    required this.currentVersionId,
    required this.version,
    required this.rules,
  });

  final String id;
  final String name;
  final String currentVersionId;
  final int version;
  final List<RateRule> rules;

  factory RateCard.fromJson(Map<String, dynamic> json) => RateCard(
        id: _stringValue(json['id']),
        name: _stringValue(json['name']),
        currentVersionId: _stringValue(json['currentVersionId']),
        version: _intValue(json['version']),
        rules: (json['rules'] as List? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(RateRule.fromJson)
            .toList(),
      );
}

class Payment {
  const Payment({
    required this.id,
    required this.employeeId,
    required this.employeeCode,
    required this.fullName,
    required this.amountPaise,
    required this.method,
    required this.description,
    required this.occurredAt,
    this.reference = '',
  });

  final String id;
  final String employeeId;
  final String employeeCode;
  final String fullName;
  final int amountPaise;
  final String method;
  final String description;
  final String occurredAt;
  final String reference;

  factory Payment.fromJson(Map<String, dynamic> json) => Payment(
        id: _stringValue(json['id']),
        employeeId: _stringValue(json['employeeId']),
        employeeCode: _stringValue(json['employeeCode']),
        fullName: _stringValue(json['fullName']),
        amountPaise: _intValue(json['amountPaise']),
        method: _stringValue(json['method']),
        description: _stringValue(json['description']),
        occurredAt: _stringValue(json['occurredAt']),
        reference: _stringValue(json['reference']),
      );
}

class DashboardData {
  const DashboardData({
    required this.totalSites,
    required this.unassigned,
    required this.assigned,
    required this.inProgress,
    required this.blocked,
    required this.completed,
    required this.approved,
    required this.delayed,
    required this.workforce,
  });

  final int totalSites;
  final int unassigned;
  final int assigned;
  final int inProgress;
  final int blocked;
  final int completed;
  final int approved;
  final int delayed;
  final List<WorkforceSummary> workforce;

  factory DashboardData.fromJson(Map<String, dynamic> json) => DashboardData(
        totalSites: _intValue(json['totalSites']),
        unassigned: _intValue(json['unassigned']),
        assigned: _intValue(json['assigned']),
        inProgress: _intValue(json['inProgress']),
        blocked: _intValue(json['blocked']),
        completed: _intValue(json['completed']),
        approved: _intValue(json['approved']),
        delayed: _intValue(json['delayed']),
        workforce: (json['workforce'] as List? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(WorkforceSummary.fromJson)
            .toList(),
      );
}

class WorkforceSummary {
  const WorkforceSummary({
    required this.fullName,
    required this.assigned,
    required this.completed,
    required this.paidPaise,
    required this.balancePaise,
  });

  final String fullName;
  final int assigned;
  final int completed;
  final int paidPaise;
  final int balancePaise;

  factory WorkforceSummary.fromJson(Map<String, dynamic> json) => WorkforceSummary(
        fullName: _stringValue(json['fullName']),
        assigned: _intValue(json['assigned']),
        completed: _intValue(json['completed']),
        paidPaise: _intValue(json['paidPaise']),
        balancePaise: _intValue(json['balancePaise']),
      );
}

class EarningsRow {
  const EarningsRow({
    required this.fullName,
    required this.employeeCode,
    required this.earnedPaise,
    required this.paidPaise,
    required this.balancePaise,
  });

  final String fullName;
  final String employeeCode;
  final int earnedPaise;
  final int paidPaise;
  final int balancePaise;

  factory EarningsRow.fromJson(Map<String, dynamic> json) => EarningsRow(
        fullName: _stringValue(json['fullName']),
        employeeCode: _stringValue(json['employeeCode']),
        earnedPaise: _intValue(json['earnedPaise']),
        paidPaise: _intValue(json['paidPaise']),
        balancePaise: _intValue(json['balancePaise']),
      );
}

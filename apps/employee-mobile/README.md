# Shivraje Admin (Flutter)

An online-first native admin app for the Shivraje workforce and payment platform. This app is separate from the field-employee experience; it uses the existing versioned API and does not change backend behavior.

## Run

The checked-in app contains the shared Flutter source. Generate the native runner directories once if they are absent, then install dependencies and start the app:

```sh
flutter create --platforms=android,ios .
flutter pub get
flutter run --dart-define=API_URL=http://10.0.2.2:8080/api/v1
```

Use `http://localhost:8080/api/v1` for Flutter desktop or web, and the appropriate reachable API host for a physical device. The `API_URL` compile-time define is preserved; the default is the Android emulator host.

## Admin features

- Sign in using a mobile number or employee code; employee/field roles are refused.
- Overview dashboard with site pipeline counts and workforce balances.
- Site create/edit/delete, search, status filters, all/week/month/quarter/custom completion-date filters, site details, team assignment, per-worker wage overrides, work start/completion, approval, rejection, and status history.
- Employee create, edit, search, and delete.
- Version-aware rate-card create, edit, and delete.
- Payment create, edit, search, and delete; linked API ledger updates remain server-managed.
- Earnings report with earned, paid, and outstanding totals.

The app is online-first and does not cache or queue writes. A `401` clears the stored session and returns to sign-in; other API errors are shown in context. Owner/admin, coordinator, and accountant accounts see only sections allowed for their role.

The history workbook import is not exposed in this Flutter app: the existing endpoint accepts multipart workbook uploads, but this app currently has no native file-picker dependency. Use the admin web app for workbook imports.

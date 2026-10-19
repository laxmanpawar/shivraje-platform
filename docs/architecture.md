# Architecture

Modular Go monolith, React admin, Flutter field app, one PostgreSQL database.

## Locked decisions

- Rate **templates** at assignment, not per-employee cards.
- Same helper share for every helper at a pump capacity.
- Completion `Date` optional on import; required to complete and to approve.
- Login: mobile number **or** employee code + password.
- Worker sees estimated wage split; ledger shows approved amounts only.
- Photos deferred.
- Field or admin can set `BLOCKED` with a reason.
- Lead installer starts and completes; helpers may block/resume.
- Admin approve posts earnings in one transaction.

## Status machine

UNASSIGNED → ASSIGNED → IN_PROGRESS ⇄ BLOCKED → COMPLETED → APPROVED  
COMPLETED → IN_PROGRESS (reject)  
ASSIGNED → CANCELLED (reassign)

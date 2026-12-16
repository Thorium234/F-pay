# Role-Based Access Control

## Principles
- Deny by default.
- Check permission on the server for every operation.
- Scope permissions to company membership and resource ownership.
- Separate platform administration from company administration.
- Keep role definitions configurable only through controlled administrative workflows.

## Suggested company roles
| Role | Typical responsibilities |
|---|---|
| Company Owner | Company-level administration and membership oversight |
| Company Admin | Users, configuration and operational settings |
| Finance Preparer | Period calculations and payment batch preparation |
| Finance Approver | Review and approve eligible batches |
| Field Officer | Farmer and delivery operations within assigned scope |
| Auditor | Read-only access to authorized records and audit evidence |
| Support | Limited operational support, no implicit financial approval |

These are starting roles. Validate them against actual company job responsibilities.

## Permission examples
`farmer.read`, `farmer.create`, `farmer.update`, `delivery.verify`, `delivery.correct`, `period.close`, `calculation.run`, `payment_batch.create`, `payment_batch.approve`, `payment.submit`, `payment.reconcile`, `provider.configure`, `audit.read`, `user.manage`.

## Segregation of duties
A maker must not approve their own payment batch when maker-checker is enabled. Enforce this in the backend, not just the UI.

## Authorization matrix
Maintain a version-controlled matrix mapping each role to permissions and scope. Add tests for every sensitive permission and negative case.

# Frontend Specification

## Applications
Define whether company console, farmer portal and platform administration share one Next.js application with role-based layouts or separate applications. Prefer the simplest maintainable approach for the pilot.

## Requirements
- Responsive layouts for low-cost Android phones, tablets and desktop.
- Clear loading, empty, success, validation and error states.
- Accessible forms and keyboard navigation.
- Pagination/filtering for large farmer, delivery and payment lists.
- Confirmation and reason capture for high-impact actions.
- No sensitive provider secrets in browser state or bundles.
- Do not treat hidden buttons or client-side role checks as security.

## Financial screens
Show gross, deductions, net, currency, calculation period, batch state and transaction state distinctly. Label pending/unknown states honestly.

## API integration
Use the BFF as the browser-facing boundary. Keep API types generated or contract-tested against the Go API where feasible. Handle session expiry and upstream errors consistently.

## UX validation
Test with actual finance operators and farmers. Avoid designing screens from developer assumptions alone.

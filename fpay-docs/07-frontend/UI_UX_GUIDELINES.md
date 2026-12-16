# UI/UX Guidelines

## Principles
- Mobile-first, responsive and fast on constrained connections.
- Clear hierarchy and readable typography.
- Use plain language for financial and operational statuses.
- Use consistent spacing, form patterns, tables/cards and confirmation dialogs.
- Provide visible focus states and adequate touch targets.
- Do not rely on colour alone to communicate status.
- Avoid unnecessary animation and heavy assets.

## Status language
Use distinct terms: Draft, Awaiting review, Approved, Submitted, Pending confirmation, Unknown, Successful, Failed, Reversed and Reconciliation required. Define colours and icons consistently.

## Destructive/high-impact actions
Require permission, clear consequences, confirmation and reason where appropriate. For financial approval or provider activation, show the exact scope and version being approved.

## Data presentation
Mask sensitive identifiers by default. Format currency with explicit currency code and locale. Show timestamps with timezone context.

## Design system
Document tokens for colours, typography, spacing, radii, elevation and responsive breakpoints in the frontend codebase. This document describes principles; the code should be the single source for actual token values.

# Payment Provider Architecture

## Goal
Allow each company to connect one or more provider accounts while keeping provider-specific behaviour behind a common Go interface.

## Core entities
- Provider catalog: provider identity and supported integration product.
- Company provider connection: tenant-owned configuration and status.
- Provider capability: verified capabilities for the exact product/account.
- Company route: explicit selection policy for a payment purpose/currency.
- Provider transaction: one external submission attempt and its lifecycle.
- Callback inbox: authenticated, deduplicated callback evidence.

## Adapter contract
Define a common interface for configuration validation, connection testing, beneficiary validation (if supported), payout submission, transaction status lookup and callback verification. Use typed request/response models and typed errors. Provider-specific fields belong in adapter configuration, not generic business tables.

## Capabilities
Examples: payout, bulk payout, beneficiary validation, status query, reversal, balance query, statement download and webhook callback. A capability is enabled only after the exact provider product and account are verified.

## Routing
- Company administrators configure routes explicitly.
- Select by company, currency, payment purpose and effective period as required.
- Never silently choose an arbitrary provider.
- Never switch provider after an unknown outcome without proving the original attempt did not execute.
- Record which route and configuration version were used for every transaction.

## Credentials
Encrypt secrets at rest. Keep encryption keys outside the database. Never return secret values from APIs or log them.

## Onboarding
Document each provider's official product, prerequisites, corporate eligibility, sandbox, production approval, limits, fees, callback setup and reconciliation evidence. Verify against official documentation and commercial agreement before implementation.

## Initial strategy
Integrate one real provider end-to-end first. A generic adapter abstraction without a tested live provider is only an architectural hypothesis.

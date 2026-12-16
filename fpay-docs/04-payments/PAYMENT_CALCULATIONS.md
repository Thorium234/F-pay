# Payment Calculations

## Purpose
Define reproducible calculations from verified agricultural records to farmer payable amounts.

## Required inputs
- Company and farmer-company relationship.
- Payment period and eligible delivery set.
- Crop/product and unit.
- Applicable rate and its effective date/source.
- Authorized additions and deductions.
- Currency and rounding policy.
- Calculation ruleset version.

## Formula model
For each eligible delivery:
`line_gross = eligible_quantity × applicable_rate`

At farmer level:
`gross_total = sum(line_gross)`
`net_payable = gross_total + approved_additions - authorized_deductions`

The exact order of operations and rounding must be defined by the company contract and validated sample statements.

## Money and quantities
- Use integer minor units or a decimal library/database NUMERIC type.
- Never use float32/float64 for currency.
- Store quantity precision and unit explicitly.
- Define conversion factors; do not assume kilograms, tonnes, litres or bags are interchangeable.
- Define rounding mode and stage.

## Snapshot
Store input references, quantity, rate, rule version, additions, deductions, gross, net, currency, calculation timestamp and creator. A snapshot must remain reproducible even if a rate changes later.

## Tests
Include zero quantity, high precision, half-way rounding, negative adjustment, missing rate, rate effective-date boundary, duplicate delivery, corrected delivery and large batch totals.

## Sign-off
Finance representatives must approve real sample calculations before production. This document is not a substitute for crop contracts or legal/tax advice.

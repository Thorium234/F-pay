HesabuDeskPro — Reset Test + SMS Layout Pack (hesabu-reset-test.zip)
==================================================================

BASE
----
Built on remote main HEAD 731d907. Contains ONLY files changed/new relative to
731d907. No schema change (schema version 44).

WHAT CHANGED
------------
1. Dedicated SystemResetService purge test for bank reconciliation
   - New src/test/java/com/schaccs/service/setup/BankReconciliationResetTest.java.
   - Seeds end-to-end through the real services/stores:
     * imports a real CSV statement via BankStatementImportService.importChecked
       (creates statement_imports file-hash row + active statement entries),
     * adds an archived/ignored history statement entry,
     * creates a BankReconciliation and posts a manual DEPOSIT item through
       BankReconciliationService.addItem (posts a ledger journal),
     * persists and asserts DB rows and in-memory stores exist, and that
       re-importing the same file is refused as duplicate.
   - Runs SystemResetService.reset() under AuthenticatedTestSession ADMIN and
     asserts:
     * DB tables bank_reconciliation, bank_reconciliation_items,
       bank_statement_entry, statement_imports, transactions and ledger_entries
       all have 0 rows,
     * BankReconciliationStore, BankStatementStore (entries, active and
       archived), StatementImportStore and LedgerStore are empty,
     * default chart of accounts, current fiscal year and the admin login are
       recreated/preserved,
     * the same statement file hash can be imported again (importChecked
       succeeds, no duplicate refusal) and the bank reconciliation store accepts
       new reconciliations.
   - No gap found in reset: SystemResetService already clears StatementImportStore
     and BankStatementStore, and the dynamic table wipe removes all bank tables;
     the new test locks this behaviour in.

2. SMS view layout — both tables visible
   - SmsView content is wrapped in a fit-to-width ScrollPane (vertical scroll
     as needed, no horizontal scroll) and added to the view with VGrow so the
     page scrolls cleanly when both cards are expanded.
   - Group recipients table: minHeight 180, prefHeight 260, maxHeight
     unlimited; paste messages table: minHeight 160, prefHeight 240.
   - Removed the VBox.setVgrow(card/table, ALWAYS) sizing that let the cards be
     squeezed/collapsed inside MainLayout's scroll wrapper; cards now use their
     natural height (minHeight USE_PREF_SIZE, maxWidth MAX_VALUE).
   - Placeholders and CONSTRAINED_RESIZE_POLICY_FLEX_LAST_COLUMN kept; no
     sending/paste behaviour changed.

FILES IN THIS ZIP (repo-relative)
---------------------------------
src/main/java/com/schaccs/ui/sms/SmsView.java
src/test/java/com/schaccs/service/setup/BankReconciliationResetTest.java (new)

HOW TO APPLY (Git Bash)
-----------------------
1. Unzip hesabu-reset-test.zip into the ROOT of your HesabuDeskPro clone
   (branch main, no other uncommitted changes).
2. From the repo root:
       bash install-fixes.sh
   The script verifies the repo/branch, moves helpers to a temp dir so they are
   not committed, copies the files in, commits with a full summary, pushes to
   origin main and removes the temp dir.

HOW TO VERIFY
-------------
- In the repo root:  mvn -B test
  Expected on this pack: 612 tests, 0 failures, 0 errors (4 skipped: 3
  pre-existing + 1 headless JavaFX guard). New test:
  BankReconciliationResetTest.
- In the app:
  * Open SMS: the "Send Fee Reminders" recipients table and the paste
    "Messages" table are both visible with their own heights; the SMS view
    scrolls vertically when both cards are expanded.
  * Settings -> Purge & Reset: bank reconciliation, statement entries and
    statement imports are wiped; the same statement file imports again without
    a duplicate-file refusal.

CAVEATS
-------
- JavaFX layout was verified by code review/compilation (no headless UI test).
- The reset test uses a temporary CSV file for the real import path; no schema
  or production code change was needed for reset.

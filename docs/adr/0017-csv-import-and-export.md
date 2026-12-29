# ADR-0017: CSV import and export

- Status: Accepted
- Date: 2026-12-29

## Context

Every transaction was typed by hand. Banks export CSV files, but each bank uses its own columns, dates, decimal separators and text encoding. Importing them must not create duplicates or change the month's budget, and there was no way to take the data out again.

## Decision

### One general parser, with a mapping per source

- `domain/csvimport` detects the delimiter, header, columns and formats. The user can correct them, and the mapping used is saved for that source.
- The mapping is saved with the cells of its header. It is reused only for a file with a line of the same cells, wherever that line is, or, without a header, when the first line reads as a transaction. Otherwise detection runs again: a wrong column could turn a balance into an amount without any error.
- Transactions on or above the header line are shown as errors, so a wrong header line can't hide them.
- A row whose currency column (`Moeda`, `Currency` or `Divisa`) holds anything but euros is an error.
- The browser decodes the file (UTF-16 by its byte order mark, then UTF-8, then Windows-1252) and sends text.
- The file is read strictly first. If its quotes are malformed, or a quoted field holds what looks like another row after a line break, it is split line by line, so stray quotes can't swallow or merge rows. Kakeibo's own export is exempt, because its notes may hold anything.

### Preview, then commit

- `POST /imports/preview` classifies the rows and writes nothing. `POST /imports` takes the rows the user kept, validates them again and stores them in one database transaction.
- The server keeps no state between the two calls. Both accept bodies up to 4 MiB; every other endpoint keeps 64 KiB.

### Duplicates

- Each imported row stores a key: a hash of source, date, signed amount, description and its position among identical rows in the file. It is unique per user, so sending a file or a request twice adds nothing. Its format is pinned by a test, because changing it would import old rows again.
- An existing transaction with the same signed amount within 3 days, whose own line isn't in the file, is only flagged. This includes lines imported before whose text has changed. Those imported into the same source count only between the file's first and last date, or a daily purchase would match the end of the previous statement. The user decides, because two equal purchases in a week are normal. Closest dates are matched first.

### Defaults that don't surprise

- Category and income kind are copied from the latest transaction with the same description. "Adds to budget" is never copied and is off unless the user ticks it.
- The page blocks Import while a ticked row's category or other source isn't visible.

### Undo

- Every import is recorded. Undoing it deletes all the transactions it created, including edited or moved ones, and fails if an involved source is archived.
- Undo locks the import record, then its transactions, then their sources.

### Export

- `GET /transactions/export` takes the list's filters. The file is UTF-8 with a byte order mark, `;` and decimal commas, which Excel expects with Portuguese settings.
- Text starting with `=`, `+`, `-`, `@`, a tab or a carriage return gets a leading `'`, so it can't run as a formula. The import removes it again.
- A transfer is negative, except into the source the list is filtered by, so a source's export adds up to its balance change.
- The import recognises the export by its header. If the file names the chosen source, signs come from its side and rows of other sources are errors. Otherwise the file is about the source common to every row, and can be copied into any source that it doesn't name. When two are common, the one the signs already fit is used, else the first row's `source`. Without a common source every row is an error.

## Alternatives considered

- **A parser per bank.** No setup, but it needs sample files and breaks when a bank changes its format.
- **Storing the upload between preview and commit.** Smaller requests, but it needs storage and cleanup for unfinished imports.
- **Skipping possible duplicates automatically.** Faster, but it would silently drop real purchases.
- **Bank connections.** A non-goal of the spec (§2.2).

## Consequences

- An imported transaction that was deleted can be imported again.
- In a file that is read line by line, a description spanning several lines gives error rows, or is cut at its first line, where a number in the text could be read as the amount.
- Line breaks and repeated spaces in a note become single spaces when an exported file is imported.
- Older history changes a source's balance, so the last step offers to reconcile it.
- Mobile can't import or export yet.

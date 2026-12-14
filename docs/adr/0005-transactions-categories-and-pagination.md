# ADR-0005: Transactions, categories and list pagination

- Status: Accepted
- Date: 2026-12-14

## Context

Phase 3 adds categories, expense and income CRUD, transfers and the transaction list (FR-02, FR-09, FR-12, FR-13, FR-15, FR-19, FR-21, FR-22). The spec leaves several rules open: what an archived source or category means for existing transactions, how adjustments are edited, whether category names must be unique, where new categories sort, and how the list is paged.

## Decision

### Validation lives in the domain

`internal/domain/txn` holds the rules as pure functions:

- `NewEntry` validates an expense or an income, `NewTransfer` validates a transfer, and `Txn.Apply` validates an edit.
- An edit is merged onto the stored transaction, and the whole result is validated again. The type never changes.
- Rules:
  - The amount must be between 1 and 10^15 cents, in EUR, and the date is required.
  - Incomes need an `incomeKind`, and expenses can't have one.
  - Extra incomes add to the budget unless told otherwise. Regular incomes never do.
  - A transfer needs two different sources and has no category.
  - Notes are trimmed, a blank note is dropped, and the limit is 500 characters.
- When `incomeKind` changes from regular to extra, `addsToBudget` defaults to true again.

The service layer checks what needs the database: that sources and categories exist and belong to the user, the category's kind, and archived state.

### Archived sources and categories

- **Archived sources:** creating, editing or deleting a transaction that involves an archived source, on any side, returns 409. An archived source's history and balance stay frozen until it is unarchived.
- **Archived categories:** new transactions can't use them, and edits can't move a transaction onto one (409). An edit that keeps the current, now archived, category is allowed.
- **System categories:** they can be renamed, recoloured and reordered, but not archived (409) or deleted (there is no route). With no unarchive endpoint, archiving one would remove it for good.
- **Error codes:** a source or category that doesn't exist, or belongs to another user, is a 400 naming the field. The client sent a bad reference, not a bad URL. A transaction id belonging to another user is a 404.

### Adjustments through `/transactions/{id}`

- Adjustments can be deleted, and their date and note edited.
- Changing the amount, the source or any other field returns 400. `TransactionUpdate` has no direction field, so an amount edit couldn't say which way the balance moves. To correct one, delete it and adjust again.

### Category names and order

- **Unique names:** a partial unique index on `(user_id, kind, lower(name)) WHERE archived_at IS NULL` stops two active categories of the same kind from sharing a name. A clash returns 409. An archived category frees its name.
- **Default position:** a new category without `sortOrder` gets the next slot of 10 after the others of its kind, below the seeded "Other" and "Other income" (999), so those stay last.

### Concurrency

- Create, edit and delete run in one database transaction.
- **Sources:** every source involved, old and new, is locked `FOR UPDATE` in UUID byte order, so concurrent writers can't deadlock.
- **Transactions:** the transaction row is locked before its sources.
- **Categories:** the category is locked `FOR SHARE`, so archiving it can't race an insert.

### List pagination

- **Order and filtering:** rows are ordered by `(date DESC, id DESC)`. The next page is filtered with the row comparison `(date, id) < (cursor_date, cursor_id)`, which the existing index `transactions_user_date_idx (user_id, date DESC, id DESC)` supports.
- **Next page:** the server fetches `limit + 1` rows. The extra row only signals that another page exists.
- **Cursor:** base64url (no padding) of `YYYY-MM-DD|<uuid>` for the last row returned. It is opaque to clients, and a malformed one is a 400.
- **Text search:** `q` uses `ILIKE` on the note or the category name (through a `LEFT JOIN`). The characters `\`, `%` and `_` are escaped so the search is literal.
- **Limits:** the default page size is 50, with a maximum of 200.

## Alternatives considered

- **Offset pagination:** rows written between requests shift the pages, so it can repeat or skip rows. Rejected because the spec asks for stable pagination.
- **A signed or JSON cursor:** a signature buys nothing, because the cursor only narrows a query that is already scoped by `user_id`. The plain format is enough.
- **Allowing edits on archived sources:** this would let old history change an archived balance. Rejected as decided on 2026-12-14.
- **`pg_trgm` index for text search:** not needed at the NFR-05 scale (10k transactions per user), because the query is already narrowed by `user_id`. Revisit if Phase 4 latency measurements show otherwise.

## Consequences

- Fixing a mistake in an archived source's history takes three steps: unarchive, edit, archive again.
- Clients must treat `nextCursor` as opaque, and must send it back with the same filters.
- A custom category can't take the name of an active one of the same kind. An archived category's name can be reused.

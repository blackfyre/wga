## Why

PocketBase creates a default `users` account collection in every new database. WGA has no visitor accounts and no feature uses the collection, so it should not be available to visitors.

## What Changes

- A migration limits every `users` access rule to superusers, disables its sign-in methods, and revokes sign-in tokens and confirmation links that were issued earlier. It applies to fresh and existing databases and keeps existing accounts.
- Verification mail is not sent on a visitor's request for an account collection that does not allow sign-in. PocketBase has no collection setting for this.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `database-baseline-bootstrap`: adds the access contract of the `users` collection.

## Non-goals

- Deleting the `users` collection, its accounts or their files.
- Changing superuser accounts, their sign-in or their password reset.

## Impact

- One reversible migration and one PocketBase hook. Rolling back the migration restores the PocketBase default rules and password sign-in, and verification mail follows the restored rule. Revoked tokens and links stay revoked.
- No new dependency or configuration.

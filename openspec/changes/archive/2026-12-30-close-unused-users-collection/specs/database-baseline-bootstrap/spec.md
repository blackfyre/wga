## ADDED Requirements

### Requirement: Closed default account collection

The system SHALL limit the PocketBase default `users` collection to superusers on fresh and existing databases. A visitor SHALL NOT be able to create, read, change or sign in to a `users` account, upload a file through the collection, or cause it to send mail. The system SHALL keep existing accounts and SHALL revoke sign-in tokens and confirmation links issued before the collection was closed.

#### Scenario: Visitor requests an account

- **WHEN** a visitor submits a new `users` record, with or without a file
- **THEN** the request is refused and no account or file is stored

#### Scenario: Visitor uses an existing account

- **WHEN** a visitor signs in to an existing `users` account or presents a sign-in token or confirmation link issued before the collection was closed
- **THEN** the request is refused

#### Scenario: Visitor requests account mail

- **WHEN** a visitor requests verification, a password reset, a one-time password or an e-mail change for a `users` account
- **THEN** no mail is sent, and the verification response is the same whether or not the account exists

#### Scenario: Existing database is migrated

- **WHEN** the project migrations run on a database that already holds `users` accounts
- **THEN** the collection is closed and the accounts are kept

#### Scenario: Superuser manages the collection

- **WHEN** a superuser signs in and manages `users` records
- **THEN** the requests succeed

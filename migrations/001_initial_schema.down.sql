-- Rollback Double-Entry Ledger Schema

DROP TRIGGER IF EXISTS trigger_update_account_balance ON entries;
DROP FUNCTION IF EXISTS update_account_balance();

DROP TABLE IF EXISTS entries;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS currencies;

DROP EXTENSION IF EXISTS "uuid-ossp";

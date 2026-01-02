-- Double-Entry Ledger Schema

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Currencies table
CREATE TABLE currencies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(3) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    precision INT DEFAULT 2,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Accounts table
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('ASSET', 'LIABILITY', 'EQUITY', 'REVENUE', 'EXPENSE')),
    currency_id UUID NOT NULL REFERENCES currencies(id),
    balance DECIMAL(19, 4) DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Transactions table
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    reference VARCHAR(255),
    description TEXT,
    posted_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Entries table
CREATE TABLE entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id),
    entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    amount DECIMAL(19, 4) NOT NULL CHECK (amount > 0),
    currency_id UUID NOT NULL REFERENCES currencies(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_accounts_code ON accounts(code);
CREATE INDEX idx_accounts_type ON accounts(type);
CREATE INDEX idx_accounts_currency_id ON accounts(currency_id);

CREATE INDEX idx_transactions_reference ON transactions(reference);
CREATE INDEX idx_transactions_posted_at ON transactions(posted_at);

CREATE INDEX idx_entries_transaction_id ON entries(transaction_id);
CREATE INDEX idx_entries_account_id ON entries(account_id);
CREATE INDEX idx_entries_currency_id ON entries(currency_id);
CREATE INDEX idx_entries_created_at ON entries(created_at);

-- Function to update account balance
CREATE OR REPLACE FUNCTION update_account_balance()
RETURNS TRIGGER AS $$
DECLARE
    account_type VARCHAR(20);
    is_debit_normal BOOLEAN;
    balance_change DECIMAL(19, 4);
BEGIN
    -- Get account type
    SELECT type INTO account_type FROM accounts WHERE id = NEW.account_id;

    -- Determine if account is debit-normal
    is_debit_normal := account_type IN ('ASSET', 'EXPENSE');

    -- Calculate balance change
    IF (NEW.entry_type = 'DEBIT' AND is_debit_normal) OR (NEW.entry_type = 'CREDIT' AND NOT is_debit_normal) THEN
        balance_change := NEW.amount;
    ELSE
        balance_change := -NEW.amount;
    END IF;

    -- Update account balance
    UPDATE accounts
    SET balance = balance + balance_change, updated_at = NOW()
    WHERE id = NEW.account_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically update account balance on entry insert
CREATE TRIGGER trigger_update_account_balance
AFTER INSERT ON entries
FOR EACH ROW
EXECUTE FUNCTION update_account_balance();

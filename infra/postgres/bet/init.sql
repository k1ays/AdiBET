CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS bets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    total_amount NUMERIC(20, 4) NOT NULL,
    total_odd NUMERIC(10, 4) NOT NULL,
    possible_win NUMERIC(20, 4) NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bets_user ON bets(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_bets_status ON bets(status);

CREATE TABLE IF NOT EXISTS bet_items (
    id UUID PRIMARY KEY,
    bet_id UUID NOT NULL REFERENCES bets(id) ON DELETE CASCADE,
    match_id UUID NOT NULL,
    market_type VARCHAR(64) NOT NULL,
    selected_outcome VARCHAR(32) NOT NULL,
    odd_value NUMERIC(8, 2) NOT NULL,
    result VARCHAR(16) NOT NULL DEFAULT 'pending'
);

CREATE INDEX IF NOT EXISTS idx_bet_items_bet ON bet_items(bet_id);
CREATE INDEX IF NOT EXISTS idx_bet_items_match ON bet_items(match_id);

CREATE TABLE IF NOT EXISTS payouts (
    id UUID PRIMARY KEY,
    bet_id UUID NOT NULL REFERENCES bets(id) ON DELETE CASCADE,
    amount NUMERIC(20, 4) NOT NULL,
    paid_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payouts_bet ON payouts(bet_id);

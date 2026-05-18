CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    type VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS email_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(64) UNIQUE NOT NULL,
    subject VARCHAR(255) NOT NULL,
    body TEXT NOT NULL
);

INSERT INTO email_templates (name, subject, body) VALUES
    ('registration', 'Welcome to AdiBET, {{.Username}}!',
     E'Hi {{.Username}},\n\nWelcome to AdiBET! Your account is ready and you can now start placing bets.\n\nGood luck!\n— AdiBET team'),
    ('bet_confirmation', 'Your bet {{.BetID}} is confirmed',
     E'Your bet has been accepted.\nBet ID: {{.BetID}}\nStake: {{.Stake}}\nPossible win: {{.PossibleWin}}\n\nGood luck!'),
    ('winning_notification', 'Congratulations on your win!',
     E'Great news! Your bet {{.BetID}} won.\nPayout: {{.Payout}} has been credited to your wallet.'),
    ('bet_lost', 'Your bet did not win',
     E'Your bet {{.BetID}} did not win this time. Better luck next time!'),
    ('password_reset', 'Reset your AdiBET password',
     E'Use this link to reset your password.')
ON CONFLICT (name) DO NOTHING;

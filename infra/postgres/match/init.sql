CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS sports (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(64) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS teams (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id UUID NOT NULL REFERENCES sports(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    country VARCHAR(64),
    strength INTEGER NOT NULL DEFAULT 50
);

CREATE INDEX IF NOT EXISTS idx_teams_sport ON teams(sport_id);

CREATE TABLE IF NOT EXISTS matches (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id UUID NOT NULL REFERENCES sports(id),
    home_team_id UUID NOT NULL REFERENCES teams(id),
    away_team_id UUID NOT NULL REFERENCES teams(id),
    start_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'scheduled',
    winner_team_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_matches_status ON matches(status);
CREATE INDEX IF NOT EXISTS idx_matches_start ON matches(start_time);

CREATE TABLE IF NOT EXISTS match_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id UUID NOT NULL UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
    home_score INTEGER NOT NULL,
    away_score INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS football_match_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id UUID NOT NULL UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
    total_corners INTEGER NOT NULL DEFAULT 0,
    total_shots INTEGER NOT NULL DEFAULT 0,
    yellow_cards INTEGER NOT NULL DEFAULT 0,
    red_cards INTEGER NOT NULL DEFAULT 0,
    possession_home INTEGER NOT NULL DEFAULT 50,
    possession_away INTEGER NOT NULL DEFAULT 50
);

CREATE TABLE IF NOT EXISTS odds (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    market_type VARCHAR(64) NOT NULL,
    outcome VARCHAR(32) NOT NULL,
    odd_value NUMERIC(8, 2) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT true,
    UNIQUE (match_id, market_type, outcome)
);

CREATE INDEX IF NOT EXISTS idx_odds_match ON odds(match_id);

INSERT INTO sports (name) VALUES
    ('Football'), ('Basketball'), ('Tennis'), ('UFC'), ('Boxing'), ('CS2'), ('Dota2')
ON CONFLICT DO NOTHING;

WITH football AS (SELECT id FROM sports WHERE name='Football')
INSERT INTO teams (sport_id, name, country, strength)
SELECT football.id, t.name, t.country, t.strength FROM football, (VALUES
    ('Real Madrid', 'Spain', 92),
    ('Barcelona', 'Spain', 88),
    ('Manchester City', 'England', 90),
    ('Liverpool', 'England', 86),
    ('Bayern Munich', 'Germany', 89),
    ('Paris Saint-Germain', 'France', 87),
    ('Juventus', 'Italy', 82),
    ('Borussia Dortmund', 'Germany', 80)
) AS t(name, country, strength)
ON CONFLICT DO NOTHING;

WITH basketball AS (SELECT id FROM sports WHERE name='Basketball')
INSERT INTO teams (sport_id, name, country, strength)
SELECT basketball.id, t.name, t.country, t.strength FROM basketball, (VALUES
    ('Lakers', 'USA', 85),
    ('Celtics', 'USA', 88),
    ('Warriors', 'USA', 84),
    ('Bucks', 'USA', 83)
) AS t(name, country, strength)
ON CONFLICT DO NOTHING;

WITH tennis AS (SELECT id FROM sports WHERE name='Tennis')
INSERT INTO teams (sport_id, name, country, strength)
SELECT tennis.id, t.name, t.country, t.strength FROM tennis, (VALUES
    ('N. Djokovic', 'Serbia', 95),
    ('C. Alcaraz', 'Spain', 92),
    ('J. Sinner', 'Italy', 90),
    ('D. Medvedev', 'Russia', 86)
) AS t(name, country, strength)
ON CONFLICT DO NOTHING;

WITH cs AS (SELECT id FROM sports WHERE name='CS2')
INSERT INTO teams (sport_id, name, country, strength)
SELECT cs.id, t.name, t.country, t.strength FROM cs, (VALUES
    ('Natus Vincere', 'Ukraine', 90),
    ('FaZe Clan', 'EU', 88),
    ('Vitality', 'France', 89),
    ('G2 Esports', 'EU', 85)
) AS t(name, country, strength)
ON CONFLICT DO NOTHING;

WITH dota AS (SELECT id FROM sports WHERE name='Dota2')
INSERT INTO teams (sport_id, name, country, strength)
SELECT dota.id, t.name, t.country, t.strength FROM dota, (VALUES
    ('Team Spirit', 'CIS', 90),
    ('PSG.LGD', 'China', 88),
    ('OG', 'EU', 84),
    ('Tundra Esports', 'EU', 86)
) AS t(name, country, strength)
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '30 seconds', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Real Madrid'
JOIN teams at ON at.sport_id = s.id AND at.name = 'Barcelona'
WHERE s.name = 'Football'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '1 minute', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Manchester City'
JOIN teams at ON at.sport_id = s.id AND at.name = 'Liverpool'
WHERE s.name = 'Football'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '2 minutes', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Bayern Munich'
JOIN teams at ON at.sport_id = s.id AND at.name = 'Borussia Dortmund'
WHERE s.name = 'Football'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '5 minutes', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Lakers'
JOIN teams at ON at.sport_id = s.id AND at.name = 'Celtics'
WHERE s.name = 'Basketball'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '3 minutes', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'N. Djokovic'
JOIN teams at ON at.sport_id = s.id AND at.name = 'C. Alcaraz'
WHERE s.name = 'Tennis'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '4 minutes', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Natus Vincere'
JOIN teams at ON at.sport_id = s.id AND at.name = 'Vitality'
WHERE s.name = 'CS2'
ON CONFLICT DO NOTHING;

INSERT INTO matches (sport_id, home_team_id, away_team_id, start_time, status)
SELECT s.id, ht.id, at.id, NOW() + INTERVAL '6 minutes', 'scheduled'
FROM sports s
JOIN teams ht ON ht.sport_id = s.id AND ht.name = 'Team Spirit'
JOIN teams at ON at.sport_id = s.id AND at.name = 'PSG.LGD'
WHERE s.name = 'Dota2'
ON CONFLICT DO NOTHING;

INSERT INTO odds (match_id, market_type, outcome, odd_value)
SELECT m.id, ot.market_type, ot.outcome, ot.value FROM matches m
JOIN sports s ON s.id = m.sport_id AND s.name = 'Football'
CROSS JOIN (VALUES
    ('home_win', 'home', 2.1),
    ('draw', 'draw', 3.4),
    ('away_win', 'away', 2.8),
    ('over_2_5_goals', 'over', 1.9),
    ('under_2_5_goals', 'under', 1.95),
    ('both_teams_score', 'yes', 1.7),
    ('both_teams_score', 'no', 2.0),
    ('over_8_5_corners', 'over', 2.0),
    ('over_3_5_cards', 'over', 2.1)
) AS ot(market_type, outcome, value)
ON CONFLICT DO NOTHING;

INSERT INTO odds (match_id, market_type, outcome, odd_value)
SELECT m.id, ot.market_type, ot.outcome, ot.value FROM matches m
JOIN sports s ON s.id = m.sport_id AND s.name IN ('Basketball','Tennis','UFC','Boxing','CS2','Dota2')
CROSS JOIN (VALUES
    ('home_win', 'home', 1.85),
    ('away_win', 'away', 2.05)
) AS ot(market_type, outcome, value)
ON CONFLICT DO NOTHING;

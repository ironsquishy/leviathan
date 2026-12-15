-- Each server's game settings as a JSON object of strings, e.g.
-- {"difficulty":"hard","max_players":"20"}. The game template defines
-- which keys are allowed, so the database doesn't need a column per game.
ALTER TABLE servers ADD COLUMN settings TEXT NOT NULL DEFAULT '{}';
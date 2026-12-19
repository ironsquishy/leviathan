-- Minecraft servers used to accept the EULA automatically (EULA=TRUE in
-- the template). Now it's a setting the user ticks. Existing servers were
-- already running with it accepted, so record that, or they'd fail the
-- new required check the next time their container is recreated.
UPDATE servers
SET settings = json_set(settings, '$.eula', 'true')
WHERE game = 'minecraft';
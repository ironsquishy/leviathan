package games

// templates is the built-in list. To add a game, add a Template here and
// a test case in games_test.go. Image settings are documented at:
//   - Minecraft: https://docker-minecraft-server.readthedocs.io
//   - Valheim:   https://github.com/community-valheim-tools/valheim-server-docker

var templates = []Template{
	{
		Key:     "minecraft",
		Name:    "Minecraft (Java)",
		Image:   "itzg/minecraft-server",
		Ports:   []Port{{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}},
		Volumes: []string{"/data"},
		Env: map[string]string{
			"EULA":            "TRUE", // accepts Mojang's EULA, required to start
			"REMOVE_OLD_MODS": "TRUE", // clear old mod jars at start, so deleted mods stay deleted
		},
		Console: []string{"rcon-cli"}, // built into the image, talks to the server over RCON
		// The image copies /mods into /data/mods at every start.
		ModsPath: "/mods",
		ModsHelp: "Mod .jar files. Set Server type to the loader they're built for (Fabric, Forge or NeoForge), then restart.",
		Settings: []Setting{
			{Key: "type", Label: "Server type", Help: "Mods need Fabric, Forge or NeoForge", Type: TypeEnum, Default: "VANILLA", Options: []string{"VANILLA", "FABRIC", "FORGE", "NEOFORGE"}, Env: "TYPE"},
			{Key: "version", Label: "Version", Help: "Minecraft version, or LATEST", Type: TypeString, Default: "LATEST", Required: true, Env: "VERSION"},
			{Key: "difficulty", Label: "Difficulty", Type: TypeEnum, Default: "normal", Options: []string{"peaceful", "easy", "normal", "hard"}, Env: "DIFFICULTY"},
			{Key: "mode", Label: "Game mode", Type: TypeEnum, Default: "survival", Options: []string{"survival", "creative", "adventure", "spectator"}, Env: "MODE"},
			{Key: "max_players", Label: "Max players", Type: TypeInt, Default: "10", Min: 1, Max: 100, Env: "MAX_PLAYERS"},
			{Key: "motd", Label: "Message of the day", Help: "Shown in the server list", Type: TypeString, Default: "A Leviathan server", Env: "MOTD"},
			{Key: "memory", Label: "Memory", Help: "RAM for the server", Type: TypeEnum, Default: "2G", Options: []string{"1G", "2G", "4G", "6G", "8G"}, Env: "MEMORY"},
		},
	},
	{
		Key:   "valheim",
		Name:  "Valheim",
		Image: "ghcr.io/community-valheim-tools/valheim-server",
		Ports: []Port{
			{HostPort: 2456, ContainerPort: 2456, Protocol: "udp"},
			{HostPort: 2457, ContainerPort: 2457, Protocol: "udp"},
		},
		Volumes: []string{"/config", "/opt/valheim"},
		// Inside the /config volume; the image loads plugins from here when
		// BepInEx is on.
		ModsPath: "/config/bepinex/plugins",
		ModsHelp: "BepInEx plugin .dll files. Turn on BepInEx in settings, then restart.",
		Settings: []Setting{
			{Key: "server_name", Label: "Server name", Help: "Shown in the server browser", Type: TypeString, Default: "Leviathan Valheim", Required: true, Env: "SERVER_NAME"},
			{Key: "world_name", Label: "World name", Type: TypeString, Default: "Dedicated", Required: true, Env: "WORLD_NAME"},
			{Key: "password", Label: "Password", Help: "Players need it to join", Type: TypeString, Required: true, Secret: true, MinLen: 5, Env: "SERVER_PASS"},
			{Key: "public", Label: "List publicly", Type: TypeBool, Default: "false", Env: "SERVER_PUBLIC"},
			{Key: "bepinex", Label: "BepInEx mods", Help: "Load the plugins in the mods folder", Type: TypeBool, Default: "false", Env: "BEPINEX"},
		},
	},
	{
		Key:   "zomboid",
		Name:  "Project Zomboid",
		Image: "danixu86/project-zomboid-dedicated-server",
		Ports: []Port{
			{HostPort: 16261, ContainerPort: 16261, Protocol: "udp"},
			{HostPort: 16262, ContainerPort: 16262, Protocol: "udp"},
		},
		// Saves and settings, then Workshop mods (so they aren't downloaded
		// again after the container is recreated).
		Volumes: []string{"/home/steam/Zomboid", "/home/steam/pz-dedicated/steamapps/workshop"},
		Settings: []Setting{
			{Key: "display_name", Label: "Server name", Help: "Shown in the server browser", Type: TypeString, Default: "Leviathan Zomboid", Required: true, Env: "DISPLAYNAME"},
			{Key: "admin_password", Label: "Admin password", Help: "For the in-game admin account", Type: TypeString, Required: true, Secret: true, MinLen: 8, Env: "ADMINPASSWORD"},
			{Key: "password", Label: "Join password", Help: "Leave empty for no password", Type: TypeString, Secret: true, Env: "PASSWORD"},
			{Key: "public", Label: "List publicly", Type: TypeBool, Default: "false", Env: "PUBLIC"},
			{Key: "memory", Label: "Memory", Help: "RAM for the server", Type: TypeEnum, Default: "4096m", Options: []string{"2048m", "4096m", "6144m", "8192m"}, Env: "MEMORY"},
		},
	},
}

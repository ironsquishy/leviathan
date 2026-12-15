---
title: Game templates
description: Which games Leviathan can host, and how templates work.
---

:::note[In progress]
Templates are being built now. The list will grow.
:::

Each game is a **template**: a Docker image, its ports, its data folder, and a list of typed settings. Leviathan renders the settings form from the template, so you never edit raw files to change a max-player count.

## First templates

| Game | Image | Default port |
| --- | --- | --- |
| Minecraft (Java) | `itzg/minecraft-server` | `25565/tcp` |
| Valheim | community image | `2456-2458/udp` |
| Project Zomboid | community image | `16261-16262/udp` |

## Mods

Each server gets a mods folder you can manage from the browser. Game-specific helpers, such as Steam Workshop import for Project Zomboid, come later.

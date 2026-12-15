---
title: Roles
description: Who can do what on a Leviathan install.
---

:::note[Planned]
Roles and permissions are being built. This page describes the design.
:::

| Rank | Can |
| --- | --- |
| **Admiral** | Everything. One per install, the owner. Cannot be removed. |
| **Captain** | Manage crew and every server. |
| **Operator** | Create, configure, start and stop servers. |
| **Crew** | Start, stop and use the console on assigned servers. |
| **Visitor** | See server status and connection details. |

Permissions are strings such as `servers.power` or `backups.restore`. A rank is a bundle of them, and some can be **scoped** to specific servers.

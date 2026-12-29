/* eslint-disable */
import * as types from './graphql';
import type { TypedDocumentNode as DocumentNode } from '@graphql-typed-document-node/core';

/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  query TwoFactor {\n    twoFactor {\n      enabled\n      recoveryCodesLeft\n    }\n  }\n": typeof types.TwoFactorDocument,
    "\n  mutation ChangePassphrase($current: String!, $newPassphrase: String!) {\n    changePassphrase(current: $current, newPassphrase: $newPassphrase)\n  }\n": typeof types.ChangePassphraseDocument,
    "\n  mutation BeginTwoFactor($passphrase: String!) {\n    beginTwoFactor(passphrase: $passphrase) {\n      secret\n      uri\n    }\n  }\n": typeof types.BeginTwoFactorDocument,
    "\n  mutation ConfirmTwoFactor($code: String!) {\n    confirmTwoFactor(code: $code)\n  }\n": typeof types.ConfirmTwoFactorDocument,
    "\n  mutation DisableTwoFactor($passphrase: String!, $code: String!) {\n    disableTwoFactor(passphrase: $passphrase, code: $code)\n  }\n": typeof types.DisableTwoFactorDocument,
    "\n  query AuditLog($limit: Int!, $before: ID, $action: String, $actor: String) {\n    auditLog(limit: $limit, before: $before, action: $action, actor: $actor) {\n      id\n      at\n      actor\n      action\n      target\n      detail\n      ip\n    }\n  }\n": typeof types.AuditLogDocument,
    "\n  query AuditActions {\n    auditActions\n  }\n": typeof types.AuditActionsDocument,
    "\n  subscription ServerLogs($id: ID!, $tail: Int!) {\n    serverLogs(id: $id, tail: $tail)\n  }\n": typeof types.ServerLogsDocument,
    "\n  mutation SendCommand($id: ID!, $command: String!) {\n    sendCommand(id: $id, command: $command)\n  }\n": typeof types.SendCommandDocument,
    "\n  query Users {\n    users {\n      id\n      username\n      role\n      createdAt\n    }\n  }\n": typeof types.UsersDocument,
    "\n  query Roles {\n    roles {\n      role\n      permissions\n    }\n  }\n": typeof types.RolesDocument,
    "\n  mutation SetUserRole($id: ID!, $role: Role!) {\n    setUserRole(id: $id, role: $role) {\n      id\n      role\n    }\n  }\n": typeof types.SetUserRoleDocument,
    "\n  mutation CreateUser($username: String!, $role: Role!) {\n    createUser(username: $username, role: $role) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n": typeof types.CreateUserDocument,
    "\n  mutation ResetPassphrase($id: ID!) {\n    resetPassphrase(id: $id) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n": typeof types.ResetPassphraseDocument,
    "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n": typeof types.DeleteUserDocument,
    "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": typeof types.GamesDocument,
    "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n": typeof types.CreateServerDocument,
    "\n  fragment HostStatsFields on HostStats {\n    at\n    cpuPercent\n    cpuCount\n    load1\n    load5\n    load15\n    memoryTotal\n    memoryUsed\n    swapTotal\n    swapUsed\n    diskTotal\n    diskUsed\n    diskFree\n    networkReceived\n    networkSent\n    uptimeSeconds\n  }\n": typeof types.HostStatsFieldsFragmentDoc,
    "\n  query HostHistory {\n    hostHistory {\n      ...HostStatsFields\n    }\n  }\n": typeof types.HostHistoryDocument,
    "\n  subscription HostStats {\n    hostStats {\n      ...HostStatsFields\n    }\n  }\n": typeof types.HostStatsDocument,
    "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n": typeof types.MeDocument,
    "\n  query Mods($serverId: ID!) {\n    mods(serverId: $serverId) {\n      name\n      size\n      modifiedAt\n    }\n  }\n": typeof types.ModsDocument,
    "\n  mutation DeleteMod($serverId: ID!, $name: String!) {\n    deleteMod(serverId: $serverId, name: $name)\n  }\n": typeof types.DeleteModDocument,
    "\n  query ServerDetail {\n    servers {\n      id\n      name\n      game\n      status\n      createdAt\n      ports {\n        hostPort\n        containerPort\n        protocol\n      }\n      settings {\n        key\n        value\n      }\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n    games {\n      key\n      name\n      hasConsole\n      hasMods\n      modsHelp\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": typeof types.ServerDetailDocument,
    "\n  query ServerChart($id: ID!, $range: ChartRange!) {\n    serverChart(id: $id, range: $range) {\n      at\n      cpuCores\n      cpuPeak\n      memoryUsed\n    }\n  }\n": typeof types.ServerChartDocument,
    "\n  mutation UpdateServerSettings($id: ID!, $settings: [SettingInput!]!) {\n    updateServerSettings(id: $id, settings: $settings) {\n      id\n      status\n      settings {\n        key\n        value\n      }\n    }\n  }\n": typeof types.UpdateServerSettingsDocument,
    "\n  mutation UpdateServerLimits($id: ID!, $limits: LimitsInput!) {\n    updateServerLimits(id: $id, limits: $limits) {\n      id\n      status\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n  }\n": typeof types.UpdateServerLimitsDocument,
    "\n  mutation DeleteServer($id: ID!, $deleteData: Boolean!) {\n    deleteServer(id: $id, deleteData: $deleteData)\n  }\n": typeof types.DeleteServerDocument,
    "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n      publicAddress\n    }\n  }\n": typeof types.ServerInfoDocument,
    "\n  subscription ServerStats($id: ID!) {\n    serverStats(id: $id) {\n      at\n      cpuCores\n      memoryUsed\n      memoryLimit\n    }\n  }\n": typeof types.ServerStatsDocument,
    "\n  query Servers {\n    servers {\n      id\n      name\n      game\n      status\n      ports {\n        hostPort\n        protocol\n      }\n    }\n    games {\n      key\n      name\n    }\n  }\n": typeof types.ServersDocument,
    "\n  mutation StartServer($id: ID!) {\n    startServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": typeof types.StartServerDocument,
    "\n  mutation StopServer($id: ID!) {\n    stopServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": typeof types.StopServerDocument,
};
const documents: Documents = {
    "\n  query TwoFactor {\n    twoFactor {\n      enabled\n      recoveryCodesLeft\n    }\n  }\n": types.TwoFactorDocument,
    "\n  mutation ChangePassphrase($current: String!, $newPassphrase: String!) {\n    changePassphrase(current: $current, newPassphrase: $newPassphrase)\n  }\n": types.ChangePassphraseDocument,
    "\n  mutation BeginTwoFactor($passphrase: String!) {\n    beginTwoFactor(passphrase: $passphrase) {\n      secret\n      uri\n    }\n  }\n": types.BeginTwoFactorDocument,
    "\n  mutation ConfirmTwoFactor($code: String!) {\n    confirmTwoFactor(code: $code)\n  }\n": types.ConfirmTwoFactorDocument,
    "\n  mutation DisableTwoFactor($passphrase: String!, $code: String!) {\n    disableTwoFactor(passphrase: $passphrase, code: $code)\n  }\n": types.DisableTwoFactorDocument,
    "\n  query AuditLog($limit: Int!, $before: ID, $action: String, $actor: String) {\n    auditLog(limit: $limit, before: $before, action: $action, actor: $actor) {\n      id\n      at\n      actor\n      action\n      target\n      detail\n      ip\n    }\n  }\n": types.AuditLogDocument,
    "\n  query AuditActions {\n    auditActions\n  }\n": types.AuditActionsDocument,
    "\n  subscription ServerLogs($id: ID!, $tail: Int!) {\n    serverLogs(id: $id, tail: $tail)\n  }\n": types.ServerLogsDocument,
    "\n  mutation SendCommand($id: ID!, $command: String!) {\n    sendCommand(id: $id, command: $command)\n  }\n": types.SendCommandDocument,
    "\n  query Users {\n    users {\n      id\n      username\n      role\n      createdAt\n    }\n  }\n": types.UsersDocument,
    "\n  query Roles {\n    roles {\n      role\n      permissions\n    }\n  }\n": types.RolesDocument,
    "\n  mutation SetUserRole($id: ID!, $role: Role!) {\n    setUserRole(id: $id, role: $role) {\n      id\n      role\n    }\n  }\n": types.SetUserRoleDocument,
    "\n  mutation CreateUser($username: String!, $role: Role!) {\n    createUser(username: $username, role: $role) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n": types.CreateUserDocument,
    "\n  mutation ResetPassphrase($id: ID!) {\n    resetPassphrase(id: $id) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n": types.ResetPassphraseDocument,
    "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n": types.DeleteUserDocument,
    "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": types.GamesDocument,
    "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n": types.CreateServerDocument,
    "\n  fragment HostStatsFields on HostStats {\n    at\n    cpuPercent\n    cpuCount\n    load1\n    load5\n    load15\n    memoryTotal\n    memoryUsed\n    swapTotal\n    swapUsed\n    diskTotal\n    diskUsed\n    diskFree\n    networkReceived\n    networkSent\n    uptimeSeconds\n  }\n": types.HostStatsFieldsFragmentDoc,
    "\n  query HostHistory {\n    hostHistory {\n      ...HostStatsFields\n    }\n  }\n": types.HostHistoryDocument,
    "\n  subscription HostStats {\n    hostStats {\n      ...HostStatsFields\n    }\n  }\n": types.HostStatsDocument,
    "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n": types.MeDocument,
    "\n  query Mods($serverId: ID!) {\n    mods(serverId: $serverId) {\n      name\n      size\n      modifiedAt\n    }\n  }\n": types.ModsDocument,
    "\n  mutation DeleteMod($serverId: ID!, $name: String!) {\n    deleteMod(serverId: $serverId, name: $name)\n  }\n": types.DeleteModDocument,
    "\n  query ServerDetail {\n    servers {\n      id\n      name\n      game\n      status\n      createdAt\n      ports {\n        hostPort\n        containerPort\n        protocol\n      }\n      settings {\n        key\n        value\n      }\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n    games {\n      key\n      name\n      hasConsole\n      hasMods\n      modsHelp\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": types.ServerDetailDocument,
    "\n  query ServerChart($id: ID!, $range: ChartRange!) {\n    serverChart(id: $id, range: $range) {\n      at\n      cpuCores\n      cpuPeak\n      memoryUsed\n    }\n  }\n": types.ServerChartDocument,
    "\n  mutation UpdateServerSettings($id: ID!, $settings: [SettingInput!]!) {\n    updateServerSettings(id: $id, settings: $settings) {\n      id\n      status\n      settings {\n        key\n        value\n      }\n    }\n  }\n": types.UpdateServerSettingsDocument,
    "\n  mutation UpdateServerLimits($id: ID!, $limits: LimitsInput!) {\n    updateServerLimits(id: $id, limits: $limits) {\n      id\n      status\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n  }\n": types.UpdateServerLimitsDocument,
    "\n  mutation DeleteServer($id: ID!, $deleteData: Boolean!) {\n    deleteServer(id: $id, deleteData: $deleteData)\n  }\n": types.DeleteServerDocument,
    "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n      publicAddress\n    }\n  }\n": types.ServerInfoDocument,
    "\n  subscription ServerStats($id: ID!) {\n    serverStats(id: $id) {\n      at\n      cpuCores\n      memoryUsed\n      memoryLimit\n    }\n  }\n": types.ServerStatsDocument,
    "\n  query Servers {\n    servers {\n      id\n      name\n      game\n      status\n      ports {\n        hostPort\n        protocol\n      }\n    }\n    games {\n      key\n      name\n    }\n  }\n": types.ServersDocument,
    "\n  mutation StartServer($id: ID!) {\n    startServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": types.StartServerDocument,
    "\n  mutation StopServer($id: ID!) {\n    stopServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": types.StopServerDocument,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 *
 *
 * @example
 * ```ts
 * const query = graphql(`query GetUser($id: ID!) { user(id: $id) { name } }`);
 * ```
 *
 * The query argument is unknown!
 * Please regenerate the types.
 */
export function graphql(source: string): unknown;

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query TwoFactor {\n    twoFactor {\n      enabled\n      recoveryCodesLeft\n    }\n  }\n"): (typeof documents)["\n  query TwoFactor {\n    twoFactor {\n      enabled\n      recoveryCodesLeft\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ChangePassphrase($current: String!, $newPassphrase: String!) {\n    changePassphrase(current: $current, newPassphrase: $newPassphrase)\n  }\n"): (typeof documents)["\n  mutation ChangePassphrase($current: String!, $newPassphrase: String!) {\n    changePassphrase(current: $current, newPassphrase: $newPassphrase)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BeginTwoFactor($passphrase: String!) {\n    beginTwoFactor(passphrase: $passphrase) {\n      secret\n      uri\n    }\n  }\n"): (typeof documents)["\n  mutation BeginTwoFactor($passphrase: String!) {\n    beginTwoFactor(passphrase: $passphrase) {\n      secret\n      uri\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ConfirmTwoFactor($code: String!) {\n    confirmTwoFactor(code: $code)\n  }\n"): (typeof documents)["\n  mutation ConfirmTwoFactor($code: String!) {\n    confirmTwoFactor(code: $code)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DisableTwoFactor($passphrase: String!, $code: String!) {\n    disableTwoFactor(passphrase: $passphrase, code: $code)\n  }\n"): (typeof documents)["\n  mutation DisableTwoFactor($passphrase: String!, $code: String!) {\n    disableTwoFactor(passphrase: $passphrase, code: $code)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query AuditLog($limit: Int!, $before: ID, $action: String, $actor: String) {\n    auditLog(limit: $limit, before: $before, action: $action, actor: $actor) {\n      id\n      at\n      actor\n      action\n      target\n      detail\n      ip\n    }\n  }\n"): (typeof documents)["\n  query AuditLog($limit: Int!, $before: ID, $action: String, $actor: String) {\n    auditLog(limit: $limit, before: $before, action: $action, actor: $actor) {\n      id\n      at\n      actor\n      action\n      target\n      detail\n      ip\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query AuditActions {\n    auditActions\n  }\n"): (typeof documents)["\n  query AuditActions {\n    auditActions\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription ServerLogs($id: ID!, $tail: Int!) {\n    serverLogs(id: $id, tail: $tail)\n  }\n"): (typeof documents)["\n  subscription ServerLogs($id: ID!, $tail: Int!) {\n    serverLogs(id: $id, tail: $tail)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SendCommand($id: ID!, $command: String!) {\n    sendCommand(id: $id, command: $command)\n  }\n"): (typeof documents)["\n  mutation SendCommand($id: ID!, $command: String!) {\n    sendCommand(id: $id, command: $command)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Users {\n    users {\n      id\n      username\n      role\n      createdAt\n    }\n  }\n"): (typeof documents)["\n  query Users {\n    users {\n      id\n      username\n      role\n      createdAt\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Roles {\n    roles {\n      role\n      permissions\n    }\n  }\n"): (typeof documents)["\n  query Roles {\n    roles {\n      role\n      permissions\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetUserRole($id: ID!, $role: Role!) {\n    setUserRole(id: $id, role: $role) {\n      id\n      role\n    }\n  }\n"): (typeof documents)["\n  mutation SetUserRole($id: ID!, $role: Role!) {\n    setUserRole(id: $id, role: $role) {\n      id\n      role\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateUser($username: String!, $role: Role!) {\n    createUser(username: $username, role: $role) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n"): (typeof documents)["\n  mutation CreateUser($username: String!, $role: Role!) {\n    createUser(username: $username, role: $role) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ResetPassphrase($id: ID!) {\n    resetPassphrase(id: $id) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n"): (typeof documents)["\n  mutation ResetPassphrase($id: ID!) {\n    resetPassphrase(id: $id) {\n      user {\n        id\n        username\n      }\n      passphrase\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n"): (typeof documents)["\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"): (typeof documents)["\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n"): (typeof documents)["\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment HostStatsFields on HostStats {\n    at\n    cpuPercent\n    cpuCount\n    load1\n    load5\n    load15\n    memoryTotal\n    memoryUsed\n    swapTotal\n    swapUsed\n    diskTotal\n    diskUsed\n    diskFree\n    networkReceived\n    networkSent\n    uptimeSeconds\n  }\n"): (typeof documents)["\n  fragment HostStatsFields on HostStats {\n    at\n    cpuPercent\n    cpuCount\n    load1\n    load5\n    load15\n    memoryTotal\n    memoryUsed\n    swapTotal\n    swapUsed\n    diskTotal\n    diskUsed\n    diskFree\n    networkReceived\n    networkSent\n    uptimeSeconds\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query HostHistory {\n    hostHistory {\n      ...HostStatsFields\n    }\n  }\n"): (typeof documents)["\n  query HostHistory {\n    hostHistory {\n      ...HostStatsFields\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription HostStats {\n    hostStats {\n      ...HostStatsFields\n    }\n  }\n"): (typeof documents)["\n  subscription HostStats {\n    hostStats {\n      ...HostStatsFields\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n"): (typeof documents)["\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Mods($serverId: ID!) {\n    mods(serverId: $serverId) {\n      name\n      size\n      modifiedAt\n    }\n  }\n"): (typeof documents)["\n  query Mods($serverId: ID!) {\n    mods(serverId: $serverId) {\n      name\n      size\n      modifiedAt\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteMod($serverId: ID!, $name: String!) {\n    deleteMod(serverId: $serverId, name: $name)\n  }\n"): (typeof documents)["\n  mutation DeleteMod($serverId: ID!, $name: String!) {\n    deleteMod(serverId: $serverId, name: $name)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ServerDetail {\n    servers {\n      id\n      name\n      game\n      status\n      createdAt\n      ports {\n        hostPort\n        containerPort\n        protocol\n      }\n      settings {\n        key\n        value\n      }\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n    games {\n      key\n      name\n      hasConsole\n      hasMods\n      modsHelp\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"): (typeof documents)["\n  query ServerDetail {\n    servers {\n      id\n      name\n      game\n      status\n      createdAt\n      ports {\n        hostPort\n        containerPort\n        protocol\n      }\n      settings {\n        key\n        value\n      }\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n    games {\n      key\n      name\n      hasConsole\n      hasMods\n      modsHelp\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ServerChart($id: ID!, $range: ChartRange!) {\n    serverChart(id: $id, range: $range) {\n      at\n      cpuCores\n      cpuPeak\n      memoryUsed\n    }\n  }\n"): (typeof documents)["\n  query ServerChart($id: ID!, $range: ChartRange!) {\n    serverChart(id: $id, range: $range) {\n      at\n      cpuCores\n      cpuPeak\n      memoryUsed\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateServerSettings($id: ID!, $settings: [SettingInput!]!) {\n    updateServerSettings(id: $id, settings: $settings) {\n      id\n      status\n      settings {\n        key\n        value\n      }\n    }\n  }\n"): (typeof documents)["\n  mutation UpdateServerSettings($id: ID!, $settings: [SettingInput!]!) {\n    updateServerSettings(id: $id, settings: $settings) {\n      id\n      status\n      settings {\n        key\n        value\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateServerLimits($id: ID!, $limits: LimitsInput!) {\n    updateServerLimits(id: $id, limits: $limits) {\n      id\n      status\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n  }\n"): (typeof documents)["\n  mutation UpdateServerLimits($id: ID!, $limits: LimitsInput!) {\n    updateServerLimits(id: $id, limits: $limits) {\n      id\n      status\n      limits {\n        memoryMB\n        cpuCores\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteServer($id: ID!, $deleteData: Boolean!) {\n    deleteServer(id: $id, deleteData: $deleteData)\n  }\n"): (typeof documents)["\n  mutation DeleteServer($id: ID!, $deleteData: Boolean!) {\n    deleteServer(id: $id, deleteData: $deleteData)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n      publicAddress\n    }\n  }\n"): (typeof documents)["\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n      publicAddress\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription ServerStats($id: ID!) {\n    serverStats(id: $id) {\n      at\n      cpuCores\n      memoryUsed\n      memoryLimit\n    }\n  }\n"): (typeof documents)["\n  subscription ServerStats($id: ID!) {\n    serverStats(id: $id) {\n      at\n      cpuCores\n      memoryUsed\n      memoryLimit\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Servers {\n    servers {\n      id\n      name\n      game\n      status\n      ports {\n        hostPort\n        protocol\n      }\n    }\n    games {\n      key\n      name\n    }\n  }\n"): (typeof documents)["\n  query Servers {\n    servers {\n      id\n      name\n      game\n      status\n      ports {\n        hostPort\n        protocol\n      }\n    }\n    games {\n      key\n      name\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation StartServer($id: ID!) {\n    startServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n"): (typeof documents)["\n  mutation StartServer($id: ID!) {\n    startServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation StopServer($id: ID!) {\n    stopServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n"): (typeof documents)["\n  mutation StopServer($id: ID!) {\n    stopServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n"];

export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}

export type DocumentType<TDocumentNode extends DocumentNode<any, any>> = TDocumentNode extends DocumentNode<  infer TType,  any>  ? TType  : never;
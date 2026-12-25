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
    "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": typeof types.GamesDocument,
    "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n": typeof types.CreateServerDocument,
    "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n": typeof types.MeDocument,
    "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n    }\n  }\n": typeof types.ServerInfoDocument,
    "\n  subscription ServerStats($id: ID!) {\n    serverStats(id: $id) {\n      at\n      cpuCores\n      memoryUsed\n      memoryLimit\n    }\n  }\n": typeof types.ServerStatsDocument,
    "\n  query Servers {\n    servers {\n      id\n      name\n      game\n      status\n      ports {\n        hostPort\n        protocol\n      }\n    }\n    games {\n      key\n      name\n    }\n  }\n": typeof types.ServersDocument,
    "\n  mutation StartServer($id: ID!) {\n    startServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": typeof types.StartServerDocument,
    "\n  mutation StopServer($id: ID!) {\n    stopServer(id: $id) {\n      __typename\n      id\n      status\n    }\n  }\n": typeof types.StopServerDocument,
};
const documents: Documents = {
    "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n": types.GamesDocument,
    "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n": types.CreateServerDocument,
    "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n": types.MeDocument,
    "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n    }\n  }\n": types.ServerInfoDocument,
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
export function graphql(source: "\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"): (typeof documents)["\n  query Games {\n    games {\n      key\n      name\n      settings {\n        key\n        label\n        help\n        type\n        default\n        required\n        secret\n        accept\n        options\n        min\n        max\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n"): (typeof documents)["\n  mutation CreateServer($input: CreateServerInput!) {\n    createServer(input: $input) {\n      id\n      name\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n"): (typeof documents)["\n  query Me {\n    me {\n      id\n      username\n      role\n      permissions\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n    }\n  }\n"): (typeof documents)["\n  query ServerInfo {\n    serverInfo {\n      version\n      commit\n      builtAt\n    }\n  }\n"];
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
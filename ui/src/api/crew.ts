import { graphql } from './gql'

// Every account, for the Crew screen. Needs users.view.
const usersQuery = /* GraphQL */ `
  query Users {
    users {
      id
      username
      role
      createdAt
    }
  }
`

// Every rank and what it allows, for the ranks table. Any logged-in user.
const rolesQuery = /* GraphQL */ `
  query Roles {
    roles {
      role
      permissions
    }
  }
`

// Change someone's rank. Needs users.manage, and both their old and new
// rank must be below yours.
const setRoleMutation = /* GraphQL */ `
  mutation SetUserRole($id: ID!, $role: Role!) {
    setUserRole(id: $id, role: $role) {
      id
      role
    }
  }
`

// Add an account. The result holds a one-time passphrase to hand over.
const createUserMutation = /* GraphQL */ `
  mutation CreateUser($username: String!, $role: Role!) {
    createUser(username: $username, role: $role) {
      user {
        id
        username
      }
      passphrase
    }
  }
`

// A new one-time passphrase for someone who forgot theirs. Logs them out.
const resetPassphraseMutation = /* GraphQL */ `
  mutation ResetPassphrase($id: ID!) {
    resetPassphrase(id: $id) {
      user {
        id
        username
      }
      passphrase
    }
  }
`

// Remove an account. Their servers stay.
const deleteUserMutation = /* GraphQL */ `
  mutation DeleteUser($id: ID!) {
    deleteUser(id: $id)
  }
`

export const UsersQuery = graphql(usersQuery)
export const RolesQuery = graphql(rolesQuery)
export const SetUserRoleMutation = graphql(setRoleMutation)
export const CreateUserMutation = graphql(createUserMutation)
export const ResetPassphraseMutation = graphql(resetPassphraseMutation)
export const DeleteUserMutation = graphql(deleteUserMutation)

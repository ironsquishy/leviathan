import { graphql } from './gql'
 
// Who is logged in. The server returns null when nobody is.
const query = /* GraphQL */ `
  query Me {
    me {
      id
      username
      role
      permissions
    }
  }
`
 
export const MeQuery = graphql(query)
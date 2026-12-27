import { graphql } from './gql'

// Your own two-factor status: on or off, and recovery codes left.
const twoFactorQuery = /* GraphQL */ `
  query TwoFactor {
    twoFactor {
      enabled
      recoveryCodesLeft
    }
  }
`

// Change your own passphrase. Ends every session, this one too.
const changePassphraseMutation = /* GraphQL */ `
  mutation ChangePassphrase($current: String!, $newPassphrase: String!) {
    changePassphrase(current: $current, newPassphrase: $newPassphrase)
  }
`

// Step 1 of turning 2FA on: a secret for the authenticator app. Nothing
// changes yet; your passphrase is asked again because it's a big change.
const beginTwoFactorMutation = /* GraphQL */ `
  mutation BeginTwoFactor($passphrase: String!) {
    beginTwoFactor(passphrase: $passphrase) {
      secret
      uri
    }
  }
`

// Step 2: prove the app works with one code. Returns ten recovery codes,
// shown this once.
const confirmTwoFactorMutation = /* GraphQL */ `
  mutation ConfirmTwoFactor($code: String!) {
    confirmTwoFactor(code: $code)
  }
`

// Turn 2FA off. code is from the app, or a recovery code.
const disableTwoFactorMutation = /* GraphQL */ `
  mutation DisableTwoFactor($passphrase: String!, $code: String!) {
    disableTwoFactor(passphrase: $passphrase, code: $code)
  }
`

export const TwoFactorQuery = graphql(twoFactorQuery)
export const ChangePassphraseMutation = graphql(changePassphraseMutation)
export const BeginTwoFactorMutation = graphql(beginTwoFactorMutation)
export const ConfirmTwoFactorMutation = graphql(confirmTwoFactorMutation)
export const DisableTwoFactorMutation = graphql(disableTwoFactorMutation)

/** Go's minimum passphrase length (minPasswordLen in internal/service/auth.go). */
export const MIN_PASSPHRASE_LENGTH = 12

import type { CodegenConfig } from '@graphql-codegen/cli'

// Reads the Go server's schema and every graphql(`...`) call in src/,
// then writes typed documents into src/api/gql/. Run: npm run codegen
const config: CodegenConfig = {
  schema: '../internal/graph/*.graphqls',
  documents: ['src/**/*.{ts,tsx}', '!src/api/gql/**'],
  ignoreNoDocuments: true,
  generates: {
    'src/api/gql/': {
      preset: 'client',
      config: {
        // Our tsconfig uses verbatimModuleSyntax and erasableSyntaxOnly:
        // type-only imports, and string unions instead of TS enums.
        useTypeImports: true,
        enumsAsTypes: true,
      },
      presetConfig: {
        fragmentMasking: false,
      },
    },
  },
}

export default config

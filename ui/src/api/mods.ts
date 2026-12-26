import { graphql } from './gql'

// The files in a pod's mods folder. Anyone who can see the pod can list
// them; only games with hasMods have a folder.
const modsQuery = /* GraphQL */ `
  query Mods($serverId: ID!) {
    mods(serverId: $serverId) {
      name
      size
      modifiedAt
    }
  }
`

// Deletes one mod file. Needs server.mods. Takes effect at the next start.
const deleteModMutation = /* GraphQL */ `
  mutation DeleteMod($serverId: ID!, $name: String!) {
    deleteMod(serverId: $serverId, name: $name)
  }
`

export const ModsQuery = graphql(modsQuery)
export const DeleteModMutation = graphql(deleteModMutation)

/** The largest file Go accepts (256 MB), checked here too so we fail fast. */
export const MAX_MOD_SIZE = 256 * 1024 * 1024

export type UploadedMod = { name: string; size: number; modifiedAt: string }

type UploadOptions = {
  /** Called as bytes go out, with a number from 0 to 1. */
  onProgress?: (fraction: number) => void
  /** Abort the upload, e.g. from a Cancel button. */
  signal?: AbortSignal
  /** '' on the web (same origin). A React Native app passes the server's address. */
  baseUrl?: string
}

/**
 * Uploads are plain HTTP, not GraphQL: POST /api/servers/{id}/mods with the
 * file in a form field called "file". It uses XMLHttpRequest instead of
 * fetch because only XMLHttpRequest reports upload progress. React Native
 * has it too.
 */
export function uploadMod(
  serverId: string,
  file: Blob,
  fileName: string,
  { onProgress, signal, baseUrl = '' }: UploadOptions = {},
): Promise<UploadedMod> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', `${baseUrl}/api/servers/${encodeURIComponent(serverId)}/mods`)
    xhr.withCredentials = true // send the session cookie
    xhr.responseType = 'json'

    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress?.(e.loaded / e.total)
    }

    xhr.onload = () => {
      // Go always answers with JSON: the saved file, or { error }.
      const body = xhr.response as (UploadedMod & { error?: string }) | null
      if (xhr.status === 201 && body) resolve(body)
      else reject(new Error(body?.error ?? `Upload failed (${xhr.status})`))
    }
    xhr.onerror = () => reject(new Error('Cannot reach server'))
    xhr.onabort = () => reject(new DOMException('Upload cancelled', 'AbortError'))

    signal?.addEventListener('abort', () => xhr.abort())

    const form = new FormData()
    form.append('file', file, fileName)
    xhr.send(form)
  })
}

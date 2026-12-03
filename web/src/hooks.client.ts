import type { ClientInit } from '@sveltejs/kit/hooks'

import { client } from '#api'
import { LOCALSTORAGE_SESSION_TOKEN } from '#lib'

export const init: ClientInit = async () => {
  client.interceptors.request.use((request) => {
    const sessionToken = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
    if (!sessionToken) return request

    request.headers['Authorization'] = 'Bearer ' + sessionToken
    return request
  })
}

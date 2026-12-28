// Calls to the backend. The access token stays in memory; the refresh token is
// kept in localStorage so a member stays signed in.

const BASE = import.meta.env.VITE_API_URL ?? 'https://api.nhomnhacnheo.fans'
const REFRESH_KEY = 'jukebox.refreshToken'

export type Member = {
  id: number
  username: string
  displayName: string
  role: 'host' | 'member'
}

type Session = { accessToken: string; refreshToken: string; member: Member }

let accessToken = ''

const MESSAGES: Record<string, string> = {
  wrong_login: 'Wrong username or password.',
  invite_unusable: 'This invite link has expired or was already used. Ask the host for a new one.',
  invalid_username: 'Username: 3 to 32 letters, numbers, dots, dashes or underscores.',
  invalid_password: 'Password: at least 8 characters.',
  invalid_display_name: 'Display name: 1 to 50 characters.',
  invalid_expiry: 'Choose between 1 minute and 7 days.',
  username_taken: 'That username is taken.',
  too_many_requests: 'Too many tries. Wait a minute, then try again.',
  not_signed_in: 'You were signed out. Log in again.',
  network: 'Cannot reach the server. Check your connection.',
  invalid_query: 'Search with 1 to 100 characters.',
  spotify_not_configured: 'Spotify is not set up on the server yet.',
  spotify_not_connected: 'Spotify is not connected. Ask the host to connect it.',
  spotify_busy: 'Spotify is busy. Wait a moment, then try again.',
  spotify_failed: 'Spotify did not answer. Try again.',
  spotify_state: 'That connection attempt ran out. Start again.',
  invalid_week: 'Title: 1 to 80 characters. Description: up to 500.',
  no_week: 'There is no week yet.',
  already_added: 'That song is already in this week.',
  search_again: 'Search for the song again, then add it.',
  not_found: 'That is no longer there.',
  aux_taken: 'Someone else is listening. You can play when they stop.',
  not_listener: 'Your turn ended. Press Play to start again.',
  no_songs: 'There are no songs to play yet.',
  no_device: 'Spotify cannot find this page. Wait a moment, then try again.',
  spotify_refused: 'Spotify refused to play. The host’s account needs Premium.',
  sdk_failed: 'The Spotify player did not load. Reload the page.',
  autoplay: 'The browser blocked the sound. Press Play.',
  moved: 'Spotify is now playing somewhere else.',
}

export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string) {
    super(MESSAGES[code] ?? 'Something went wrong. Try again.')
    this.status = status
    this.code = code
  }
}

async function request<T>(path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  if (accessToken) headers.Authorization = `Bearer ${accessToken}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let res: Response
  try {
    res = await fetch(BASE + path, {
      method: body === undefined ? 'GET' : 'POST',
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'network')
  }
  const data = res.status === 204 ? undefined : await res.json().catch(() => undefined)
  if (!res.ok) throw new ApiError(res.status, data?.error ?? '')
  return data as T
}

function start(session: Session): Member {
  accessToken = session.accessToken
  localStorage.setItem(REFRESH_KEY, session.refreshToken)
  return session.member
}

export function signOut() {
  accessToken = ''
  localStorage.removeItem(REFRESH_KEY)
}

// Gets a new access token. A rejected refresh token is thrown away; a network
// failure keeps it for the next try.
async function refresh(): Promise<boolean> {
  const refreshToken = localStorage.getItem(REFRESH_KEY)
  if (!refreshToken) return false
  accessToken = ''
  try {
    accessToken = (await request<{ accessToken: string }>('/auth/refresh', { refreshToken })).accessToken
    return true
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      signOut()
      return false
    }
    throw error
  }
}

// A request that needs a signed-in member; renews an expired access token once.
async function authed<T>(path: string, body?: unknown): Promise<T> {
  try {
    return await request<T>(path, body)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || !(await refresh())) throw error
    return request<T>(path, body)
  }
}

/** The signed-in member, or null when there is none. */
export async function currentMember(): Promise<Member | null> {
  if (!(await refresh())) return null
  return request<Member>('/auth/me')
}

export async function logIn(username: string, password: string): Promise<Member> {
  accessToken = ''
  return start(await request<Session>('/auth/login', { username, password }))
}

export async function register(
  token: string,
  username: string,
  password: string,
  displayName: string,
): Promise<Member> {
  accessToken = ''
  return start(await request<Session>('/auth/register', { token, username, password, displayName }))
}

export const checkInvite = (token: string) => request<void>('/invites/check', { token })

export const createInvite = (expiresInMinutes: number) =>
  authed<{ token: string; expiresAt: string }>('/invites', { expiresInMinutes })

export type SpotifyStatus = { configured: boolean; connected: boolean; expiresAt?: string }

export const spotifyStatus = () => authed<SpotifyStatus>('/spotify')

export const spotifyConnect = () => authed<{ url: string }>('/spotify/connect', {})

export const spotifyCallback = (code: string, state: string) =>
  authed<{ expiresAt: string }>('/spotify/callback', { code, state })

export type Track = {
  uri: string
  title: string
  artists: string
  album: string
  imageUrl?: string
  url?: string
}

export const searchTracks = (query: string) =>
  authed<{ tracks: Track[] }>(`/search?q=${encodeURIComponent(query)}`)

export type WeekSummary = { id: number; number: number; title: string; description: string; startedAt: string }

export type Pick = Track & { id: number; pickedBy: string; addedAt: string; mine: boolean }

export type Week = WeekSummary & { picks: Pick[] }

export const listWeeks = () => authed<{ weeks: WeekSummary[] }>('/weeks')

export const getWeek = (id: number) => authed<Week>(`/weeks/${id}`)

export const startWeek = (title: string, description: string) =>
  authed<{ id: number }>('/weeks', { title, description })

export const editWeek = (title: string, description: string) =>
  authed<void>('/weeks/current', { title, description })

export const deleteWeek = (id: number) => authed<void>(`/weeks/${id}/delete`, {})

export const addPick = (uri: string) => authed<void>('/picks', { uri })

export const removePick = (id: number) => authed<void>(`/picks/${id}/remove`, {})

/** What the jukebox is doing, for every member. */
export type Playback = {
  status: 'idle' | 'playing' | 'paused'
  listener?: string
  mine: boolean
  song?: Pick
  positionMs: number
}

export const getPlayback = () => authed<Playback>('/playback')

export const playbackToken = () => authed<{ accessToken: string }>('/playback/token', {})

/** Without a song: resumes the last one, or starts the first. */
export const startPlayback = (deviceId: string, pickId?: number) =>
  authed<Playback>('/playback/play', { deviceId, pickId })

/** Plays the song after `uri`, unless that is no longer the current one. */
export const skipSong = (deviceId: string, uri: string) => authed<Playback>('/playback/skip', { deviceId, uri })

export const reportPlayback = (deviceId: string, uri: string, positionMs: number, paused: boolean) =>
  authed<void>('/playback/report', { deviceId, uri, positionMs, paused })

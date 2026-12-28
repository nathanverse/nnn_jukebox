// The music player of this page: Spotify's Web Playback SDK, driven by the
// backend's answers. It lives outside React, so music goes on while the host
// visits the settings page.
import { useSyncExternalStore } from 'react'
import { ApiError, getPlayback, playbackToken, reportPlayback, skipSong, startPlayback, type Pick, type Playback } from './api'

const REPORT_MS = 10_000

type SdkTrack = { uri: string; linked_from?: { uri: string | null } }
type SdkState = { paused: boolean; position: number; duration: number; track_window: { current_track: SdkTrack | null } }
type SdkPlayer = {
  connect(): Promise<boolean>
  disconnect(): void
  activateElement(): Promise<void>
  pause(): Promise<void>
  resume(): Promise<void>
  addListener(event: string, listener: (value: never) => void): void
}

declare global {
  interface Window {
    onSpotifyWebPlaybackSDKReady?: () => void
    Spotify?: {
      Player: new (options: { name: string; getOAuthToken: (use: (token: string) => void) => void }) => SdkPlayer
    }
  }
}

export type PlayerState = {
  /** What the backend says; undefined until the first answer. */
  playback?: Playback
  /** This page is the listener. */
  active: boolean
  song: Pick | null
  paused: boolean
  /** The position at the time `at`. */
  positionMs: number
  at: number
  durationMs: number
  /** Waiting for a song to start. */
  busy: boolean
  /** Why this page cannot play at all. */
  blocked: '' | 'browser' | 'spotify'
  error: string
}

const START: PlayerState = {
  active: false,
  song: null,
  paused: false,
  positionMs: 0,
  at: 0,
  durationMs: 0,
  busy: false,
  blocked: '',
  error: '',
}

let state = START
const watchers = new Set<() => void>()

function set(change: Partial<PlayerState>) {
  state = { ...state, ...change }
  watchers.forEach((watcher) => watcher())
}

export const usePlayer = () =>
  useSyncExternalStore(
    (watcher) => {
      watchers.add(watcher)
      return () => watchers.delete(watcher)
    },
    () => state,
  )

export const positionNow = (s: PlayerState) =>
  Math.min(s.positionMs + (s.paused || !s.at ? 0 : Date.now() - s.at), s.durationMs || Infinity)

let player: SdkPlayer | null = null
let deviceId = ''
let timers: number[] = []
// The track Spotify really plays for the current song. It may differ from the
// one asked for, because Spotify swaps in the copy licensed for the country.
let actual = ''
let previous = ''
let hasPlayed = false
let pending: SdkState | null = null

const message = (code: string) => new ApiError(0, code).message

/** Connects this page to Spotify, once. Nothing plays until play(). */
export function connect() {
  if (timers.length) return
  timers = [window.setInterval(tick, 1000), window.setInterval(poll, REPORT_MS)]
  void poll()
  if (window.Spotify) {
    createPlayer()
    return
  }
  window.onSpotifyWebPlaybackSDKReady = createPlayer
  const script = document.createElement('script')
  script.src = 'https://sdk.scdn.co/spotify-player.js'
  script.onerror = () => {
    script.remove()
    set({ error: message('sdk_failed') })
  }
  document.head.append(script)
}

/** Stops the music and forgets everything, on log out. */
export function disconnect() {
  timers.forEach(clearInterval)
  timers = []
  player?.disconnect()
  player = null
  deviceId = ''
  set(START)
}

function createPlayer() {
  if (player || !timers.length || !window.Spotify) return
  const mine = new window.Spotify.Player({
    name: 'Jukebox',
    getOAuthToken: (use) =>
      void playbackToken().then(
        ({ accessToken }) => {
          if (state.blocked === 'spotify') set({ blocked: '' })
          use(accessToken)
        },
        (failure: ApiError) => {
          if (failure.code.startsWith('spotify_not_')) set({ blocked: 'spotify' })
          else set({ error: failure.message })
        },
      ),
  })
  player = mine
  const on = <T>(event: string, listener: (value: T) => void) =>
    mine.addListener(event, (value: T) => {
      if (player === mine) listener(value)
    })
  on<{ device_id: string }>('ready', ({ device_id }) => {
    deviceId = device_id
  })
  on('not_ready', () => {
    deviceId = ''
  })
  on('initialization_error', () => set({ blocked: 'browser' }))
  on('authentication_error', () => set({ error: message('spotify_failed') }))
  on('account_error', () => set({ error: message('spotify_refused') }))
  on('autoplay_failed', () => set({ paused: true, error: message('autoplay') }))
  on<SdkState | null>('player_state_changed', (next) => {
    // While a request runs, the state may already be about the new song.
    if (state.busy) pending = next
    else follow(next)
  })
  void mine.connect()
}

const wait = (ms: number) => new Promise((done) => setTimeout(done, ms))

// Runs a request that starts a song, and follows the song it started.
async function change(request: () => Promise<Playback>) {
  pending = null
  set({ busy: true, error: '' })
  try {
    for (let attempt = 1; ; attempt++) {
      try {
        // The page gets its device a moment after it opens.
        if (!deviceId) throw new ApiError(0, 'no_device')
        const playback = await request()
        previous = playback.song?.uri === state.song?.uri ? '' : actual
        actual = ''
        hasPlayed = false
        set({
          playback,
          active: true,
          song: playback.song ?? null,
          paused: false,
          positionMs: playback.positionMs,
          at: Date.now(),
          durationMs: 0,
        })
        break
      } catch (failure) {
        const { code } = failure as ApiError
        if (attempt >= 4 || !['no_device', 'network', 'spotify_busy', 'spotify_failed'].includes(code)) throw failure
        await wait(1500)
      }
    }
  } catch (failure) {
    // The player already says who is listening.
    stop((failure as ApiError).code === 'aux_taken' ? '' : (failure as Error).message)
  }
  set({ busy: false })
  if (pending && state.active) follow(pending)
  pending = null
}

// This page is no longer the listener.
function stop(error = '') {
  if (state.active) void player?.pause()
  set({ active: false, error })
  void poll()
}

/**
 * Plays a song from the start. Without one, or for the current one, it switches
 * between pause and play. Call it from a click, so the browser allows sound.
 */
export function play(pick?: Pick) {
  if (state.busy) return
  void player?.activateElement()
  if (state.active && (!pick || pick.uri === state.song?.uri)) {
    set({ error: '' })
    void (state.paused ? player?.resume() : player?.pause())
    return
  }
  void change(() => startPlayback(deviceId, pick?.id))
}

export function skip() {
  const uri = state.song?.uri
  if (!state.active || state.busy || !uri) return
  void change(() => skipSong(deviceId, uri))
}

function follow(next: SdkState | null) {
  if (!state.active || !state.song) return
  if (!next) {
    // Null also comes before the song has reached this page.
    if (hasPlayed) stop(message('moved'))
    return
  }
  const track = next.track_window.current_track
  if (!track) return
  if (!actual) {
    const wanted = track.uri === state.song.uri || track.linked_from?.uri === state.song.uri
    if (!wanted && track.uri === previous) return // still about the song before
    actual = track.uri
  }
  // Spotify has no "song ended" event. At the end it stops at 0, or goes on
  // with a song of its own choice.
  if (track.uri !== actual || (hasPlayed && next.paused && next.position === 0)) {
    skip()
    return
  }
  if (!next.paused) hasPlayed = true
  const paused = next.paused && (hasPlayed || state.paused)
  const changed = paused !== state.paused
  set({ paused, positionMs: next.position, at: Date.now(), durationMs: next.duration })
  if (changed) void poll()
}

// The fallback for an end that came without any event.
function tick() {
  const { active, busy, paused, positionMs, at, durationMs } = state
  if (active && !busy && !paused && durationMs && positionMs + Date.now() - at > durationMs + 3000) skip()
}

// The listener reports to the backend; everyone else asks it.
async function poll() {
  const song = state.song
  if (state.active && song) {
    if (state.busy) return
    try {
      await reportPlayback(deviceId, song.uri, Math.round(positionNow(state)), state.paused)
    } catch (failure) {
      // Other failures pass: the next report may work.
      if ((failure as ApiError).code === 'not_listener' && state.active && !state.busy) stop((failure as Error).message)
    }
    return
  }
  if (document.hidden) return
  try {
    const playback = await getPlayback()
    if (timers.length && !state.active) set({ playback })
  } catch {
    // The next poll may work; the song list shows its own errors.
  }
}

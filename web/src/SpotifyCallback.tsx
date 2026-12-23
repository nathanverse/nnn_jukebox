import { useEffect, useState } from 'react'
import { spotifyCallback } from './api'

// The code works once, so it is sent once, however often the effect runs.
let sent: Promise<unknown> | null = null

function finish(): Promise<unknown> {
  const params = new URLSearchParams(location.search)
  const code = params.get('code')
  if (!code) return Promise.reject(new Error('Spotify was not connected.'))
  return spotifyCallback(code, params.get('state') ?? '')
}

/** Where Spotify sends the host back after consent. */
function SpotifyCallback({ onDone }: { onDone: () => void }) {
  const [error, setError] = useState('')

  useEffect(() => {
    sent ??= finish()
    sent.then(onDone, (failure: Error) => setError(failure.message))
  }, [onDone])

  return (
    <main className="card">
      <h1>Connecting Spotify</h1>
      {error ? (
        <>
          <p role="alert">{error}</p>
          <button className="pill ghost" onClick={onDone}>
            Back
          </button>
        </>
      ) : (
        <p>One moment…</p>
      )}
    </main>
  )
}

export default SpotifyCallback

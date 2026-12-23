import { useEffect, useState } from 'react'
import { spotifyConnect, spotifyStatus, type SpotifyStatus } from './api'

const date = (at: string) => new Date(at).toLocaleDateString(undefined, { dateStyle: 'medium' })

/** Host only: connect the Spotify account the jukebox plays through. */
function SpotifyLink() {
  const [status, setStatus] = useState<SpotifyStatus | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    spotifyStatus().then(setStatus, (failure: Error) => setError(failure.message))
  }, [])

  const connect = async () => {
    setBusy(true)
    setError('')
    try {
      location.assign((await spotifyConnect()).url)
    } catch (failure) {
      setError((failure as Error).message)
      setBusy(false)
    }
  }

  return (
    <section className="panel">
      <h2>Spotify</h2>
      {status && !status.configured && <p>Spotify is not set up on the server yet.</p>}
      {status?.configured && (
        <>
          <p>
            {status.connected
              ? `Connected until ${date(status.expiresAt!)}.`
              : status.expiresAt
                ? 'The connection has expired.'
                : 'Not connected.'}
          </p>
          <button className={`pill ${status.connected ? 'ghost' : 'primary'}`} onClick={connect} disabled={busy}>
            {status.connected || status.expiresAt ? 'Reconnect' : 'Connect Spotify'}
          </button>
        </>
      )}
      {error && <p role="alert">{error}</p>}
    </section>
  )
}

export default SpotifyLink

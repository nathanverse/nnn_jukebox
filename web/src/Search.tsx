import { useEffect, useState } from 'react'
import { searchTracks, type Track } from './api'

/** Song search. Adding a song to a week comes later. */
function Search() {
  const [query, setQuery] = useState('')
  // The answer for one query; older answers are ignored.
  const [result, setResult] = useState<{ query: string; tracks: Track[]; error: string } | null>(null)
  const wanted = query.trim()
  const ready = wanted.length >= 2

  useEffect(() => {
    if (wanted.length < 2) return
    let stale = false
    const timer = setTimeout(() => {
      searchTracks(wanted).then(
        ({ tracks }) => !stale && setResult({ query: wanted, tracks, error: '' }),
        (failure: Error) => !stale && setResult({ query: wanted, tracks: [], error: failure.message }),
      )
    }, 400)
    return () => {
      stale = true
      clearTimeout(timer)
    }
  }, [wanted])

  const current = ready && result?.query === wanted ? result : null

  return (
    <section className="panel">
      <h2>Find a song</h2>
      <label className="field">
        <span>Title or artist</span>
        <input type="search" maxLength={100} value={query} onChange={(e) => setQuery(e.target.value)} />
      </label>
      <p role="status">
        {ready && !current && 'Searching…'}
        {current && !current.error && current.tracks.length === 0 && 'No songs found.'}
      </p>
      {current?.error && <p role="alert">{current.error}</p>}
      {current && current.tracks.length > 0 && (
        <>
          <ul className="tracks">
            {current.tracks.map((track) => (
              <li key={track.uri}>
                {track.imageUrl ? <img src={track.imageUrl} alt="" width={48} height={48} /> : <span className="cover" />}
                <div>
                  <a href={track.url} target="_blank" rel="noreferrer">
                    {track.title}
                  </a>
                  <small>
                    {track.artists} · {track.album}
                  </small>
                </div>
              </li>
            ))}
          </ul>
          <small>Results from Spotify</small>
        </>
      )}
    </section>
  )
}

export default Search

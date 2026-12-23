import { useEffect, useState } from 'react'
import { searchTracks, type Track } from './api'

/** The right side of the jukebox page. Adding a song to a week comes later. */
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
    <section className="songs" aria-label="Songs">
      <input
        type="search"
        aria-label="Search songs"
        placeholder="Search Spotify"
        maxLength={100}
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      <div className="list-h">
        <h2>{ready ? 'Search results' : 'This week’s picks'}</h2>
        {current && current.tracks.length > 0 && <small>{current.tracks.length} from Spotify</small>}
      </div>
      <div className="list">
        <p role="status">
          {!ready && 'No picks yet.'}
          {ready && !current && 'Searching…'}
          {current && !current.error && current.tracks.length === 0 && 'No songs found.'}
        </p>
        {current?.error && <p role="alert">{current.error}</p>}
        <ul className="tracks">
          {current?.tracks.map((track) => (
            <li key={track.uri}>
              {track.imageUrl ? <img src={track.imageUrl} alt="" width={44} height={44} /> : <span className="cover" />}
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
      </div>
    </section>
  )
}

export default Search

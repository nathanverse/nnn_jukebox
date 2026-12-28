import { useEffect, useState, type ReactNode } from 'react'
import { addPick, getWeek, removePick, searchTracks, type Track, type Week, type WeekSummary } from './api'
import DeleteWeek from './DeleteWeek'
import { PauseIcon, PlayIcon } from './icons'
import { play, usePlayer } from './playback'

const ADDED = new Intl.DateTimeFormat(undefined, {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

type Props = {
  weeks: WeekSummary[] | undefined
  current: Week | null
  isHost: boolean
  /** Reloads the weeks after a change. */
  onChange: () => Promise<void>
}

function Row({ track, children }: { track: Track; children?: ReactNode }) {
  return (
    <li>
      {track.imageUrl ? <img src={track.imageUrl} alt="" width={44} height={44} /> : <span className="cover" />}
      <div className="title">
        <a href={track.url} target="_blank" rel="noreferrer">
          {track.title}
        </a>
        <small>
          {track.artists} · {track.album}
        </small>
      </div>
      {children}
    </li>
  )
}

/** The right side of the jukebox page: search, the songs of a week, and history. */
function Songs({ weeks, current, isHost, onChange }: Props) {
  const [query, setQuery] = useState('')
  // The answer for one query; older answers are ignored.
  const [result, setResult] = useState<{ query: string; tracks: Track[]; error: string } | null>(null)
  const [past, setPast] = useState<Week | null>(null)
  const [deleting, setDeleting] = useState<Week | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const player = usePlayer()
  const wanted = query.trim()
  const searching = wanted.length >= 2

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

  const found = searching && result?.query === wanted ? result : null
  const shown = past ?? current
  const added = new Set(current?.picks.map((pick) => pick.uri))

  const change = async (action: () => Promise<unknown>) => {
    setBusy(true)
    setError('')
    try {
      await action()
    } catch (failure) {
      setError((failure as Error).message)
    }
    await onChange()
    setBusy(false)
  }

  const open = (id: number) => {
    setQuery('')
    setError('')
    if (id === current?.id) {
      setPast(null)
      return
    }
    getWeek(id).then(setPast, (failure: Error) => setError(failure.message))
  }

  // Someone else is listening, or this page cannot play.
  const { playback } = player
  const cannotPlay =
    !player.active && (!!player.blocked || (!!playback && playback.status !== 'idle' && !playback.mine))
  const removable = !past && !!current?.picks.some((pick) => pick.mine || isHost)

  let heading = 'This week’s picks'
  if (searching) heading = 'Search results'
  else if (past) heading = `Week ${past.number} · ${past.title}`

  return (
    <section className="songs" aria-label="Songs">
      <div className="songs-col">
        <input
          type="search"
          aria-label="Search songs"
          placeholder="Search Spotify to add a song"
          maxLength={100}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        {searching && past && current && <small>Adds to the current week (Week {current.number})</small>}
        <div className="list-h">
          <h2>{heading}</h2>
          {found && found.tracks.length > 0 && <small>{found.tracks.length} from Spotify</small>}
          {isHost && !searching && shown && (
            <button className="pill ghost" onClick={() => setDeleting(shown)}>
              Delete week
            </button>
          )}
        </div>
        {error && <p role="alert">{error}</p>}
        <div className="list">
          {searching ? (
            <>
              <p role="status">
                {!found && 'Searching…'}
                {found && !found.error && found.tracks.length === 0 && 'No songs found.'}
              </p>
              {found?.error && <p role="alert">{found.error}</p>}
              <ul className="tracks">
                {found?.tracks.map((track) => (
                  <Row key={track.uri} track={track}>
                    <button
                      className="pill primary"
                      disabled={busy || !current || added.has(track.uri)}
                      onClick={() => change(() => addPick(track.uri))}
                    >
                      {added.has(track.uri) ? 'Added' : 'Add'}
                    </button>
                  </Row>
                ))}
              </ul>
              {found && !current && <small>Songs can be added once the host starts a week.</small>}
            </>
          ) : (
            <>
              <p role="status">
                {weeks && !shown && 'No week yet. The host starts the first one.'}
                {shown && shown.picks.length === 0 && 'No picks yet.'}
              </p>
              {shown && shown.picks.length > 0 && (
                <div className={removable ? 'picks' : 'picks fixed'}>
                  <div className="head" aria-hidden="true">
                    <span>Song</span>
                    <span>Picked by</span>
                    <span>Added</span>
                  </div>
                  <ul className="tracks">
                    {shown.picks.map((pick) => {
                      const on = !past && player.active && player.song?.uri === pick.uri
                      const cover = pick.imageUrl ? (
                        <img src={pick.imageUrl} alt="" width={44} height={44} />
                      ) : (
                        <span className="cover" />
                      )
                      return (
                        <li key={pick.id} aria-current={on || undefined}>
                          {past ? (
                            <div className="song">
                              {cover}
                              <div>
                                <a href={pick.url} target="_blank" rel="noreferrer">
                                  {pick.title}
                                </a>
                                <small>{pick.artists}</small>
                              </div>
                            </div>
                          ) : (
                            <button
                              className="song"
                              aria-label={`${on && !player.paused ? 'Pause' : 'Play'} ${pick.title}`}
                              disabled={cannotPlay || player.busy}
                              onClick={() => play(pick)}
                            >
                              <span className="art">
                                {cover}
                                {!cannotPlay && <i>{on && !player.paused ? <PauseIcon /> : <PlayIcon />}</i>}
                              </span>
                              <span>
                                <strong>
                                  {on && <span className="dot" />}
                                  {pick.title}
                                </strong>
                                <small>{pick.artists}</small>
                              </span>
                            </button>
                          )}
                          <b>{pick.pickedBy}</b>
                          <time dateTime={pick.addedAt}>{ADDED.format(new Date(pick.addedAt))}</time>
                          {!past && (pick.mine || isHost) && (
                            <button
                              className="remove"
                              aria-label={`Remove ${pick.title}`}
                              disabled={busy}
                              onClick={() => change(() => removePick(pick.id))}
                            >
                              Remove
                            </button>
                          )}
                        </li>
                      )
                    })}
                  </ul>
                </div>
              )}
            </>
          )}
        </div>
      </div>
      <div className="history">
        <h2>History</h2>
        <ul>
          {weeks?.map((week) => (
            <li key={week.id}>
              <button aria-current={week.id === shown?.id} onClick={() => open(week.id)}>
                {week.id === current?.id ? (
                  <strong>Current week</strong>
                ) : (
                  <>
                    <strong>Week {week.number}</strong>
                    <small>{new Date(week.startedAt).toLocaleDateString(undefined, { dateStyle: 'medium' })}</small>
                    <span>{week.title}</span>
                  </>
                )}
              </button>
            </li>
          ))}
        </ul>
      </div>
      {deleting && (
        <DeleteWeek
          week={deleting}
          previous={deleting.id === current?.id ? weeks?.[1] : undefined}
          onClose={() => setDeleting(null)}
          onDeleted={() => {
            setDeleting(null)
            setPast(null)
            void onChange()
          }}
        />
      )}
    </section>
  )
}

export default Songs

import { useCallback, useEffect, useState } from 'react'
import { getWeek, listWeeks, type Member, type Week, type WeekSummary } from './api'
import Songs from './Songs'
import './jukebox.css'

type Props = { member: Member; onHost: () => void; onLogOut: () => void }

/**
 * The main page (design task 01): the jukebox on the left, songs on the right.
 * Playback is not built, so the left side says so.
 */
function Jukebox({ member, onHost, onLogOut }: Props) {
  // undefined while loading; newest first.
  const [weeks, setWeeks] = useState<WeekSummary[]>()
  const [current, setCurrent] = useState<Week | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(
    () =>
      listWeeks()
        .then(async ({ weeks }) => {
          setCurrent(weeks.length ? await getWeek(weeks[0].id) : null)
          setWeeks(weeks)
          setError('')
        })
        .catch((failure: Error) => setError(failure.message)),
    [],
  )

  useEffect(() => {
    void load()
  }, [load])

  return (
    <main className="page">
      <section className="stage" aria-label="Jukebox">
        <nav>
          <span>Hi, {member.displayName}</span>
          <a href="/releases" lang="vi">
            Có gì mới
          </a>
          {member.role === 'host' && (
            <button className="pill ghost" onClick={onHost}>
              Host settings
            </button>
          )}
          <button className="pill ghost" onClick={onLogOut}>
            Log out
          </button>
        </nav>
        {current && (
          <>
            <h1>
              <span className="wk">Week {current.number}</span>
              {current.title}
            </h1>
            <p className="desc">{current.description}</p>
          </>
        )}
        {weeks && !current && <h1>No week yet</h1>}
        {error && <p role="alert">{error}</p>}
        <div className="now">
          <p className="lead">The jukebox is not playing yet.</p>
          <p>Playback is still to be built.</p>
        </div>
      </section>
      <Songs weeks={weeks} current={current} isHost={member.role === 'host'} onChange={load} />
    </main>
  )
}

export default Jukebox

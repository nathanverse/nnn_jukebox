import type { Member } from './api'
import Search from './Search'
import './jukebox.css'

type Props = { member: Member; onHost: () => void; onLogOut: () => void }

/**
 * The main page (design task 01): the jukebox on the left, songs on the right.
 * Weeks and playback are not built, so the left side says so.
 */
function Jukebox({ member, onHost, onLogOut }: Props) {
  return (
    <main className="page">
      <section className="stage" aria-label="Jukebox">
        <nav>
          <span>Hi, {member.displayName}</span>
          {member.role === 'host' && (
            <button className="pill ghost" onClick={onHost}>
              Host settings
            </button>
          )}
          <button className="pill ghost" onClick={onLogOut}>
            Log out
          </button>
        </nav>
        <h1>No week yet</h1>
        <div className="now">
          <p className="lead">The jukebox is not playing yet.</p>
          <p>Playback is still to be built.</p>
        </div>
      </section>
      <Search />
    </main>
  )
}

export default Jukebox

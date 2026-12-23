import Invite from './Invite'
import SpotifyLink from './SpotifyLink'
import WeekSettings from './WeekSettings'

/** Host only. The backend enforces the role. */
function HostSettings({ onBack }: { onBack: () => void }) {
  return (
    <main className="card">
      <h1>Host settings</h1>
      <WeekSettings />
      <SpotifyLink />
      <Invite />
      <button className="pill ghost" onClick={onBack}>
        Back to the jukebox
      </button>
    </main>
  )
}

export default HostSettings

import Invite from './Invite'
import SpotifyLink from './SpotifyLink'

/** Host only. The backend enforces the role. */
function HostSettings({ onBack }: { onBack: () => void }) {
  return (
    <main className="card">
      <h1>Host settings</h1>
      <SpotifyLink />
      <Invite />
      <button className="pill ghost" onClick={onBack}>
        Back to the jukebox
      </button>
    </main>
  )
}

export default HostSettings
